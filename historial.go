package main

import (
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	snapshotVersion = 1
	snapshotBatch   = 4096
	snapshotExt     = ".snapshot.gz"
)

type snapshotRef struct {
	timestamp int64
	file      string
}

type snapshotHeader struct {
	Version int
	Root    string
	Count   int
}

type snapshotEntry struct {
	Name      string
	Parent    int
	Folder    bool
	Allocated uint64
	Logical   uint64
}

// recordHistory retains the previous successful scan even when a new one is interrupted.
func recordHistory(ctx context.Context, history string, current *catalogue, at time.Time) error {
	current.summary.Captured = at.UnixMilli()
	if history == "" {
		return errors.New("no local history directory available")
	}
	root := current.summary.Root
	key := sha256.Sum256([]byte(fmt.Sprintf("%08x:%s", volumeSerial(root), strings.ToLower(root))))
	dir := filepath.Join(history, fmt.Sprintf("%x", key[:16]))
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	snapshots, err := listSnapshots(dir)
	if err != nil {
		return err
	}
	current.references = historyReferences(snapshots, at)
	if len(current.references) > 0 {
		current.summary.References = make(map[string]int64, len(current.references))
		for key, reference := range current.references {
			current.summary.References[key] = reference.timestamp
		}
	}
	saved, err := saveSnapshot(ctx, dir, current, at)
	if err != nil {
		return err
	}
	snapshots = append(snapshots, saved)
	sortSnapshots(snapshots)
	pruneSnapshots(snapshots, current.references, at)
	return nil
}

func listSnapshots(dir string) ([]snapshotRef, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var snapshots []snapshotRef
	for _, file := range files {
		name, found := strings.CutSuffix(file.Name(), snapshotExt)
		if !found || !file.Type().IsRegular() {
			continue
		}
		stamp, suffix, found := strings.Cut(name, "-")
		if !found || suffix == "" {
			continue
		}
		value, err := strconv.ParseInt(stamp, 10, 64)
		if err == nil && value > 0 {
			snapshots = append(snapshots, snapshotRef{value, filepath.Join(dir, file.Name())})
		}
	}
	sortSnapshots(snapshots)
	return snapshots, nil
}

func sortSnapshots(snapshots []snapshotRef) {
	slices.SortFunc(snapshots, func(a, b snapshotRef) int {
		return cmp.Or(cmp.Compare(b.timestamp, a.timestamp), cmp.Compare(a.file, b.file))
	})
}

func historyReferences(snapshots []snapshotRef, at time.Time) map[string]snapshotRef {
	references := make(map[string]snapshotRef)
	thresholds := map[string]int64{
		"30d": at.AddDate(0, 0, -30).UnixMilli(),
		"3m":  at.AddDate(0, -3, 0).UnixMilli(),
		"6m":  at.AddDate(0, -6, 0).UnixMilli(),
	}
	for _, base := range snapshots {
		if base.timestamp > at.UnixMilli() {
			continue
		}
		if _, ok := references["previous"]; !ok {
			references["previous"] = base
		}
		for period, threshold := range thresholds {
			if _, found := references[period]; !found && base.timestamp <= threshold {
				references[period] = base
			}
		}
	}
	return references
}

func pruneSnapshots(snapshots []snapshotRef, references map[string]snapshotRef, now time.Time) {
	preserve := make(map[string]bool)
	for _, reference := range references {
		preserve[reference.file] = true
	}
	buckets := make(map[string]bool)
	for index, snapshot := range snapshots {
		date := time.UnixMilli(snapshot.timestamp).UTC()
		age := now.Sub(date)
		var bucket string
		switch {
		case age < 7*24*time.Hour:
			bucket = date.Format("2006-01-02")
		case age < 42*24*time.Hour:
			year, week := date.ISOWeek()
			bucket = fmt.Sprintf("%d-W%02d", year, week)
		case !date.Before(now.AddDate(-1, 0, 0)):
			bucket = date.Format("2006-01")
		}
		keep := index < 2 || preserve[snapshot.file] || (bucket != "" && !buckets[bucket])
		if bucket != "" {
			buckets[bucket] = true
		}
		if !keep {
			_ = os.Remove(snapshot.file)
		}
	}
}

func saveSnapshot(ctx context.Context, dir string, current *catalogue, at time.Time) (snapshotRef, error) {
	file, err := os.CreateTemp(dir, ".guardando-")
	if err != nil {
		return snapshotRef{}, err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	stamp := at.UnixMilli()
	suffix := strings.TrimPrefix(filepath.Base(file.Name()), ".guardando-")
	destination := filepath.Join(dir, strconv.FormatInt(stamp, 10)+"-"+suffix+snapshotExt)

	stream, err := gzip.NewWriterLevel(file, gzip.BestSpeed)
	if err != nil {
		return snapshotRef{}, err
	}
	defer stream.Close()
	encoder := gob.NewEncoder(stream)
	if err := encoder.Encode(snapshotHeader{snapshotVersion, current.summary.Root, len(current.entries)}); err != nil {
		return snapshotRef{}, err
	}
	batch := make([]snapshotEntry, 0, snapshotBatch)
	for block := range slices.Chunk(current.entries, snapshotBatch) {
		if err := ctx.Err(); err != nil {
			return snapshotRef{}, err
		}
		batch = batch[:0]
		for _, item := range block {
			batch = append(batch, snapshotEntry{
				Name: item.name, Parent: item.parent, Folder: item.folder, Allocated: item.Allocated, Logical: item.Logical,
			})
		}
		if err := encoder.Encode(batch); err != nil {
			return snapshotRef{}, err
		}
	}
	if err := stream.Close(); err != nil {
		return snapshotRef{}, err
	}
	if err := file.Sync(); err != nil {
		return snapshotRef{}, err
	}
	if err := file.Close(); err != nil {
		return snapshotRef{}, err
	}
	if err := ctx.Err(); err != nil {
		return snapshotRef{}, err
	}
	if err := os.Rename(file.Name(), destination); err != nil {
		return snapshotRef{}, err
	}
	return snapshotRef{stamp, destination}, nil
}

func readSnapshot(ctx context.Context, reference snapshotRef, root string) (*catalogue, error) {
	file, err := os.Open(reference.file)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	stream, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	reader := gob.NewDecoder(stream)
	var header snapshotHeader
	if err := reader.Decode(&header); err != nil {
		return nil, err
	}
	if header.Version != snapshotVersion || !samePath(root, header.Root) || header.Count < 1 {
		return nil, errors.New("snapshot does not match the scan")
	}
	data := &catalogue{
		summary:  scanSummary{Root: header.Root, Captured: reference.timestamp},
		children: make(map[int][]int),
	}
	var batch []snapshotEntry
	for len(data.entries) < header.Count {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// Gob leaves omitted zero fields untouched in reused slice elements.
		// Clear their parent, type and sizes before decoding the next batch.
		clear(batch[:cap(batch)])
		if err := reader.Decode(&batch); err != nil {
			return nil, err
		}
		if len(batch) == 0 || len(batch) > snapshotBatch || len(batch) > header.Count-len(data.entries) {
			return nil, errors.New("invalid snapshot batch")
		}
		for _, item := range batch {
			id := len(data.entries)
			if id == 0 {
				if item.Parent != -1 || !item.Folder {
					return nil, errors.New("invalid snapshot root")
				}
			} else {
				if item.Parent < 0 || item.Parent >= id || !data.entries[item.Parent].folder ||
					item.Name == "" || item.Name == "." || item.Name == ".." || strings.ContainsAny(item.Name, `\/:`) {
					return nil, errors.New("invalid snapshot entry")
				}
				data.children[item.Parent] = append(data.children[item.Parent], id)
			}
			data.entries = append(data.entries, entry{
				sizes: sizes{Allocated: item.Allocated, Logical: item.Logical},
				name:  item.Name, parent: item.Parent, folder: item.Folder,
			})
		}
	}
	if err := reader.Decode(&batch); err == nil {
		return nil, errors.New("extra snapshot data")
	} else if !errors.Is(err, io.EOF) {
		return nil, err
	}
	return data, nil
}
