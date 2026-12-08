package main

import (
	"cmp"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// Low bits of the WinDirStat 2.9.3 scan report's item flags, from Item.h.
const (
	typeDrive     = 1 << 1
	typeDirectory = 1 << 2
	typeFile      = 1 << 3
	pageSize      = 50
)

type sizes struct {
	Allocated uint64 `json:"allocated"`
	Logical   uint64 `json:"logical"`
}

func (s sizes) value(logical bool) uint64 {
	if logical {
		return s.Logical
	}
	return s.Allocated
}

type entry struct {
	sizes
	name   string
	parent int
	folder bool
}

type scanSummary struct {
	sizes
	Root         string           `json:"root"`
	Files        int              `json:"files"`
	Folders      int              `json:"folders"`
	Volume       *volumeUsage     `json:"volume,omitempty"`
	Captured     int64            `json:"captured"`
	References   map[string]int64 `json:"references,omitempty"`
	HistoryError bool             `json:"historyError,omitempty"`
}

type catalogue struct {
	summary    scanSummary
	entries    []entry
	children   map[int][]int
	order      [2][]int
	types      []extensionTotal
	aliases    map[int]folderLabel
	references map[string]snapshotRef
	compareMu  sync.Mutex
	comparison *spaceComparison
}

type resultRow struct {
	sizes
	ID     int          `json:"id"`
	Name   string       `json:"name"`
	Path   string       `json:"path"`
	Folder bool         `json:"folder"`
	Parent int          `json:"parent"`
	Alias  *folderLabel `json:"alias,omitempty"`
	Change string       `json:"change,omitempty"`
	Delta  int64        `json:"delta,omitempty"`
}

type extensionTotal struct {
	sizes
	Extension string `json:"extension"`
	Files     int    `json:"files"`
}

type resultPage struct {
	Rows     []resultRow         `json:"rows"`
	Crumbs   []resultRow         `json:"crumbs,omitempty"`
	Tiles    []resultRow         `json:"tiles,omitempty"`
	Types    []extensionTotal    `json:"types,omitempty"`
	Count    int                 `json:"count"`
	Page     int                 `json:"page"`
	Pages    int                 `json:"pages"`
	Baseline int64               `json:"baseline,omitempty"`
	Movement *comparisonMovement `json:"movement,omitempty"`
}

type comparisonMovement struct {
	Increased uint64 `json:"increased"`
	Reduced   uint64 `json:"reduced"`
}

func reportReader(input io.Reader, header ...string) (*csv.Reader, error) {
	reader := csv.NewReader(input)
	reader.ReuseRecord = true
	columns, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read WinDirStat header: %w", err)
	}
	if len(columns) < len(header) {
		return nil, fmt.Errorf("unexpected WinDirStat report columns: %q", columns)
	}
	columns[0] = strings.TrimPrefix(columns[0], "\ufeff")
	if !slices.EqualFunc(columns[:len(header)], header, strings.EqualFold) {
		return nil, fmt.Errorf("unexpected WinDirStat report columns: %q", columns)
	}
	return reader, nil
}

func readSizes(logical, physical string) (sizes, error) {
	size, err := strconv.ParseUint(logical, 10, 64)
	if err != nil {
		return sizes{}, err
	}
	allocated, err := strconv.ParseUint(physical, 10, 64)
	return sizes{Logical: size, Allocated: allocated}, err
}

func reportPath(value string) string {
	return filepath.Clean(strings.TrimPrefix(value, `\\?\`))
}

func importScan(ctx context.Context, root string, input io.Reader) (*catalogue, error) {
	reader, err := reportReader(input, "Name", "Files", "Folders", "Logical Size", "Physical Size",
		"Attributes", "Last Change", "WinDirStat Attributes", "Index")
	if err != nil {
		return nil, err
	}
	data := &catalogue{summary: scanSummary{Root: root}, children: make(map[int][]int)}
	type directory struct {
		path string
		id   int
	}
	var parents []directory
	extensions := make(map[string]extensionTotal)
	for line := 1; ; line++ {
		if line%512 == 1 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		flags, err := strconv.ParseUint(record[7], 0, 32)
		if err != nil {
			return nil, err
		}
		if flags&(typeDrive|typeDirectory|typeFile) == 0 {
			continue
		}
		itemSize, err := readSizes(record[3], record[4])
		if err != nil {
			return nil, err
		}
		path := reportPath(record[0])
		id := len(data.entries)
		folder := flags&(typeDrive|typeDirectory) != 0
		if id == 0 {
			if !folder || !samePath(path, root) {
				return nil, fmt.Errorf("WinDirStat report does not match the scan root")
			}
			name := root
			if len(root) > 3 {
				name = filepath.Base(root)
			}
			data.entries = append(data.entries, entry{sizes: itemSize, name: name, parent: -1, folder: true})
			parents = append(parents, directory{path, id})
			data.summary.sizes = itemSize
			continue
		}

		parentPath := filepath.Dir(path)
		for len(parents) > 0 && !samePath(parentPath, parents[len(parents)-1].path) {
			parents = parents[:len(parents)-1]
		}
		if len(parents) == 0 {
			return nil, fmt.Errorf("WinDirStat report item has no parent at row %d", line+1)
		}
		parent := parents[len(parents)-1].id
		name := strings.Clone(filepath.Base(path))
		data.entries = append(data.entries, entry{sizes: itemSize, name: name, parent: parent, folder: folder})
		data.children[parent] = append(data.children[parent], id)
		if folder {
			data.summary.Folders++
			parents = append(parents, directory{path, id})
		} else {
			data.summary.Files++
			ext := strings.ToLower(filepath.Ext(name))
			total := extensions[ext]
			total.Extension = ext
			total.Files++
			total.Allocated += itemSize.Allocated
			total.Logical += itemSize.Logical
			extensions[ext] = total
		}
	}
	if len(data.entries) == 0 {
		return nil, fmt.Errorf("empty WinDirStat scan report")
	}
	data.summary.Volume = readVolumeUsage(root)
	for _, total := range extensions {
		data.types = append(data.types, total)
	}
	for index := range data.order {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		ids := make([]int, len(data.entries)-1)
		for i := range ids {
			ids[i] = i + 1
		}
		logical := index == 1
		data.sortBySize(ids, logical)
		data.order[index] = ids
	}
	return data, nil
}

func (c *catalogue) sortBySize(ids []int, logical bool) {
	slices.SortFunc(ids, func(a, b int) int {
		if bySize := cmp.Compare(c.entries[b].value(logical), c.entries[a].value(logical)); bySize != 0 {
			return bySize
		}
		return cmp.Compare(a, b)
	})
}

func (c *catalogue) path(id int) string {
	if id == 0 {
		return c.summary.Root
	}
	var names []string
	for current := id; current > 0; current = c.entries[current].parent {
		names = append(names, c.entries[current].name)
	}
	names = append(names, c.summary.Root)
	slices.Reverse(names)
	return filepath.Join(names...)
}

func (c *catalogue) directoryFor(id int) string {
	if id < 0 || id >= len(c.entries) {
		return ""
	}
	if !c.entries[id].folder {
		id = c.entries[id].parent
	}
	return c.path(id)
}

func (c *catalogue) row(id int) resultRow {
	item := c.entries[id]
	row := resultRow{sizes: item.sizes, ID: id, Name: item.name, Path: c.path(id), Folder: item.folder, Parent: item.parent}
	if label, ok := c.aliases[id]; ok {
		row.Alias = &label
	}
	return row
}

func (c *catalogue) addAliases(locations []knownFolder) {
	c.aliases = make(map[int]folderLabel)
	if volume := filepath.VolumeName(c.summary.Root); volume != "" && samePath(c.summary.Root, volume+"\\") {
		for _, id := range c.children[0] {
			if item := c.entries[id]; item.folder && strings.EqualFold(item.name, "$Recycle.Bin") {
				c.aliases[id] = folderLabel{"Papelera de reciclaje", "Recycle Bin"}
				break
			}
		}
	}
	for _, location := range locations {
		relative, err := filepath.Rel(c.summary.Root, location.Path)
		if err != nil || relative == ".." || strings.HasPrefix(relative, `..\`) {
			continue
		}
		id := 0
		if relative != "." {
			for name := range strings.SplitSeq(relative, `\`) {
				next := -1
				for _, candidate := range c.children[id] {
					item := c.entries[candidate]
					if item.folder && samePath(item.name, name) {
						next = candidate
						if item.name == name {
							break
						}
					}
				}
				id = next
				if id < 0 {
					break
				}
			}
		}
		if id >= 0 {
			c.aliases[id] = location.folderLabel
		}
	}
}

func searchKey(text string) string {
	return strings.Map(func(r rune) rune {
		switch lower := unicode.ToLower(r); lower {
		case 'á':
			return 'a'
		case 'é':
			return 'e'
		case 'í':
			return 'i'
		case 'ó':
			return 'o'
		case 'ú', 'ü':
			return 'u'
		default:
			if lower >= 0x300 && lower <= 0x36f {
				return -1
			}
			return lower
		}
	}, text)
}

func pageBounds(count, size, requested int) (start, end, page, pages int) {
	pages = max(1, (count+size-1)/size)
	page = min(max(1, requested), pages)
	return (page - 1) * size, min(page*size, count), page, pages
}

func (c *catalogue) browse(parent int, diagram, logical, ascending bool, requested int) (resultPage, bool) {
	if parent < 0 || parent >= len(c.entries) || !c.entries[parent].folder {
		return resultPage{}, false
	}
	ids := slices.Clone(c.children[parent])
	c.sortBySize(ids, logical)
	if ascending && !diagram {
		slices.Reverse(ids)
	}
	start, end, page, pages := pageBounds(len(ids), pageSize, requested)
	result := resultPage{Rows: make([]resultRow, 0, end-start), Count: len(ids), Page: page, Pages: pages}
	for id := parent; id >= 0; id = c.entries[id].parent {
		result.Crumbs = append(result.Crumbs, c.row(id))
	}
	slices.Reverse(result.Crumbs)
	for _, id := range ids[start:end] {
		result.Rows = append(result.Rows, c.row(id))
	}
	if !diagram {
		return result, true
	}
	other := resultRow{ID: -1}
	for _, id := range ids {
		item := c.entries[id]
		if item.value(logical) == 0 {
			break
		}
		if len(result.Tiles) < 14 {
			result.Tiles = append(result.Tiles, c.row(id))
		} else {
			other.sizes.Allocated += item.Allocated
			other.sizes.Logical += item.Logical
		}
	}
	if other.value(logical) > 0 {
		result.Tiles = append(result.Tiles, other)
	}
	result.Types = slices.Clone(c.types)
	slices.SortFunc(result.Types, func(a, b extensionTotal) int {
		return cmp.Or(cmp.Compare(b.value(logical), a.value(logical)), cmp.Compare(a.Extension, b.Extension))
	})
	result.Types = result.Types[:min(len(result.Types), 12)]
	return result, true
}

func (c *catalogue) search(ctx context.Context, name, kind string, minimum uint64, logical, ascending bool, requested int) resultPage {
	page := max(1, min(requested, len(c.entries)/pageSize+1))
	order := c.order[0]
	if logical {
		order = c.order[1]
	}
	result := resultPage{Rows: make([]resultRow, 0, pageSize), Page: page}
	// Track the final full page as well, so an out-of-range request can still return a usable page.
	last := make([]int, pageSize)
	for index := range order {
		if index%1024 == 0 && ctx.Err() != nil {
			break
		}
		var id int
		if ascending {
			id = order[len(order)-1-index]
		} else {
			id = order[index]
		}
		item := c.entries[id]
		if item.value(logical) < minimum {
			if !ascending {
				break
			}
			continue
		}
		if (kind == "files" && item.folder) || (kind == "folders" && !item.folder) {
			continue
		}
		if name != "" && !strings.Contains(searchKey(item.name), name) {
			label, known := c.aliases[id]
			if !known || (!strings.Contains(searchKey(label.Spanish), name) && !strings.Contains(searchKey(label.English), name)) {
				continue
			}
		}
		last[result.Count%pageSize] = id
		if result.Count/pageSize+1 == page {
			result.Rows = append(result.Rows, c.row(id))
		}
		result.Count++
	}
	start, end, actual, pages := pageBounds(result.Count, pageSize, page)
	result.Page, result.Pages = actual, pages
	if actual != page {
		for _, id := range last[:end-start] {
			result.Rows = append(result.Rows, c.row(id))
		}
	}
	return result
}
