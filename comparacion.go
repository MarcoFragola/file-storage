package main

import (
	"cmp"
	"context"
	"errors"
	"math"
	"os"
	"slices"
)

var errMissingReference = errors.New("no saved scan for this period")

type spaceComparison struct {
	reference snapshotRef
	current   *catalogue
	previous  *catalogue
	matched   []int // Previous index plus one, or zero when the path is new.
	reverse   []int // Current index plus one, or zero when the path is missing.
	changed   []uint8
	missing   map[int][]int
	movements map[int]sizeMovement
}

type sizeMovement struct {
	increased sizes
	reduced   sizes
}

func (s *sizeMovement) add(item sizeMovement) {
	s.increased.Allocated += item.increased.Allocated
	s.increased.Logical += item.increased.Logical
	s.reduced.Allocated += item.reduced.Allocated
	s.reduced.Logical += item.reduced.Logical
}

const (
	allocatedChanged = 1 << iota
	logicalChanged
	bothChanged = allocatedChanged | logicalChanged
)

func (c *catalogue) compare(ctx context.Context, period string, aliases []knownFolder) (*spaceComparison, error) {
	reference, found := c.references[period]
	if !found {
		return nil, errMissingReference
	}
	c.compareMu.Lock()
	defer c.compareMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.comparison != nil && c.comparison.reference == reference {
		return c.comparison, nil
	}
	previous, err := readSnapshot(ctx, reference, c.summary.Root)
	if err != nil {
		return nil, err
	}
	previous.addAliases(aliases)
	result, err := compareCatalogues(ctx, c, previous, reference)
	if err == nil {
		c.comparison = result
	}
	return result, err
}

func compareCatalogues(ctx context.Context, current, previous *catalogue, reference snapshotRef) (*spaceComparison, error) {
	diff := &spaceComparison{
		reference: reference, current: current, previous: previous,
		matched: make([]int, len(current.entries)), reverse: make([]int, len(previous.entries)),
		changed: make([]uint8, len(current.entries)), missing: make(map[int][]int),
		movements: make(map[int]sizeMovement),
	}
	diff.matched[0], diff.reverse[0] = 1, 1
	byName := make(map[string]int)
	for index, item := range current.entries {
		if index%4096 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		previousID := diff.matched[index] - 1
		if previousID < 0 {
			diff.changed[index] = bothChanged
			continue
		}
		oldItem := previous.entries[previousID]
		if oldItem.Allocated != item.Allocated {
			diff.changed[index] |= allocatedChanged
		}
		if oldItem.Logical != item.Logical {
			diff.changed[index] |= logicalChanged
		}

		oldChildren := previous.children[previousID]
		if len(oldChildren) == 0 {
			continue
		}
		clear(byName)
		for _, child := range oldChildren {
			byName[previous.entries[child].name] = child
		}
		for _, child := range current.children[index] {
			next := current.entries[child]
			prior, ok := byName[next.name]
			if ok && previous.entries[prior].folder == next.folder {
				diff.matched[child], diff.reverse[prior] = prior+1, child+1
			}
		}
		for _, child := range oldChildren {
			if diff.reverse[child] == 0 {
				diff.missing[index] = append(diff.missing[index], child)
				diff.changed[index] |= bothChanged
			}
		}
	}
	// Zero net change must not hide a branch whose children grew and shrank.
	for index := len(current.entries) - 1; index >= 0; index-- {
		if index%4096 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if diff.changed[index] == 0 {
			continue
		}
		item := current.entries[index]
		if index > 0 {
			diff.changed[item.parent] |= diff.changed[index]
		}
		if item.folder && diff.matched[index] != 0 {
			diff.collectFolderMovement(index)
		}
	}
	return diff, nil
}

func (d *spaceComparison) collectFolderMovement(id int) {
	var movement sizeMovement
	for _, child := range d.current.children[id] {
		if d.changed[child] != 0 {
			movement.add(d.movement(child))
		}
	}
	for _, child := range d.missing[id] {
		movement.add(d.movement(-child - 1))
	}
	// If there are no measured changes below this folder, its own delta is the finest detail available.
	direct := d.movement(id)
	if movement.increased.Allocated == 0 && movement.reduced.Allocated == 0 {
		movement.increased.Allocated, movement.reduced.Allocated = direct.increased.Allocated, direct.reduced.Allocated
	}
	if movement.increased.Logical == 0 && movement.reduced.Logical == 0 {
		movement.increased.Logical, movement.reduced.Logical = direct.increased.Logical, direct.reduced.Logical
	}
	d.movements[id] = movement
}

func (d *spaceComparison) movement(id int) sizeMovement {
	if id < 0 {
		return sizeMovement{reduced: d.previous.entries[-(id + 1)].sizes}
	}
	if children, ok := d.movements[id]; ok {
		return children
	}
	now := d.current.entries[id].sizes
	var old sizes
	if prior := d.matched[id] - 1; prior >= 0 {
		old = d.previous.entries[prior].sizes
	}
	return sizeMovement{
		increased: sizes{now.Allocated - min(now.Allocated, old.Allocated), now.Logical - min(now.Logical, old.Logical)},
		reduced:   sizes{old.Allocated - min(now.Allocated, old.Allocated), old.Logical - min(now.Logical, old.Logical)},
	}
}

func storageDelta(now, old uint64) int64 {
	if now >= old {
		return int64(min(now-old, math.MaxInt64))
	}
	return -int64(min(old-now, math.MaxInt64))
}

func (d *spaceComparison) hasChange(id int, logical bool) bool {
	bit := uint8(allocatedChanged)
	if logical {
		bit = logicalChanged
	}
	return id < 0 || d.changed[id]&bit != 0
}

func (d *spaceComparison) delta(id int, logical bool) int64 {
	if id < 0 {
		return storageDelta(0, d.previous.entries[-(id+1)].value(logical))
	}
	item := d.current.entries[id].value(logical)
	match := d.matched[id] - 1
	if match < 0 {
		return storageDelta(item, 0)
	}
	return storageDelta(item, d.previous.entries[match].value(logical))
}

func (d *spaceComparison) row(id int, logical bool) resultRow {
	var row resultRow
	if id < 0 {
		row = d.previous.row(-(id + 1))
		row.ID = id
		row.Parent = -row.Parent - 1
		previousParent := -(row.Parent + 1)
		if current := d.reverse[previousParent]; current > 0 {
			row.Parent = current - 1
		}
		row.Change = "removed"
		if info, err := os.Lstat(row.Path); !errors.Is(err, os.ErrNotExist) && (err != nil || info.IsDir() == row.Folder) {
			row.Change = "unseen"
		}
	} else {
		row = d.current.row(id)
		switch {
		case d.matched[id] == 0:
			row.Change = "new"
		case d.delta(id, logical) != 0:
			row.Change = "changed"
		case d.hasChange(id, logical):
			row.Change = "inside"
		}
	}
	row.Delta = d.delta(id, logical)
	return row
}

func (d *spaceComparison) compareSize(id int, logical bool) uint64 {
	if id < 0 {
		return d.previous.entries[-(id + 1)].value(logical)
	}
	return d.current.entries[id].value(logical)
}

func (d *spaceComparison) browse(parent int, logical bool, order, direction string, changedOnly bool, requested int) (resultPage, bool) {
	inDirection := func(id int) bool {
		switch direction {
		case "increase":
			return d.movement(id).increased.value(logical) > 0
		case "decrease":
			return d.movement(id).reduced.value(logical) > 0
		default:
			return true
		}
	}
	var ids []int
	if parent < 0 {
		old := -(parent + 1)
		if old <= 0 || old >= len(d.previous.entries) || !d.previous.entries[old].folder || d.reverse[old] != 0 {
			return resultPage{}, false
		}
		for _, child := range d.previous.children[old] {
			if inDirection(-child - 1) {
				ids = append(ids, -child-1)
			}
		}
	} else {
		if parent >= len(d.current.entries) || !d.current.entries[parent].folder {
			return resultPage{}, false
		}
		for _, child := range d.current.children[parent] {
			if (!changedOnly || d.hasChange(child, logical)) && inDirection(child) {
				ids = append(ids, child)
			}
		}
		for _, child := range d.missing[parent] {
			if inDirection(-child - 1) {
				ids = append(ids, -child-1)
			}
		}
	}
	slices.SortFunc(ids, func(a, b int) int {
		if order == "change" {
			if byChange := cmp.Compare(d.changeMagnitude(b, logical, direction), d.changeMagnitude(a, logical, direction)); byChange != 0 {
				return byChange
			}
		}
		before, after := d.compareSize(a, logical), d.compareSize(b, logical)
		if order == "ascending" {
			return cmp.Or(cmp.Compare(before, after), cmp.Compare(a, b))
		}
		return cmp.Or(cmp.Compare(after, before), cmp.Compare(a, b))
	})
	start, end, page, pages := pageBounds(len(ids), pageSize, requested)
	movement := d.movement(parent)
	result := resultPage{
		Rows: make([]resultRow, 0, end-start), Count: len(ids), Page: page, Pages: pages, Baseline: d.reference.timestamp,
		Movement: &comparisonMovement{Increased: movement.increased.value(logical), Reduced: movement.reduced.value(logical)},
	}
	for id := parent; ; {
		row := d.row(id, logical)
		result.Crumbs = append(result.Crumbs, row)
		if id == 0 {
			break
		}
		id = row.Parent
	}
	slices.Reverse(result.Crumbs)
	for _, id := range ids[start:end] {
		result.Rows = append(result.Rows, d.row(id, logical))
	}
	return result, true
}

func (d *spaceComparison) changeMagnitude(id int, logical bool, direction string) uint64 {
	movement := d.movement(id)
	switch direction {
	case "increase":
		return movement.increased.value(logical)
	case "decrease":
		return movement.reduced.value(logical)
	default:
		return max(movement.increased.value(logical), movement.reduced.value(logical))
	}
}
