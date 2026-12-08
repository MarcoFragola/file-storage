package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

type duplicateFile struct {
	sizes
	ID   int    `json:"id"`
	Path string `json:"path"`
	Name string `json:"name"`
}

type duplicateGroup struct {
	Logical uint64 `json:"logical"`
	Sampled bool   `json:"sampled"`
	Files   []int  `json:"-"`
}

type duplicates struct {
	groups []duplicateGroup
	files  []duplicateFile
}

type duplicateGroupView struct {
	duplicateGroup
	ID     int             `json:"id"`
	Copies int             `json:"copies"`
	Files  []duplicateFile `json:"files"`
}

type duplicatePage struct {
	Groups []duplicateGroupView `json:"groups"`
	Count  int                  `json:"count"`
	Page   int                  `json:"page"`
	Pages  int                  `json:"pages"`
}

type duplicateFilePage struct {
	Files []duplicateFile `json:"files"`
	More  bool            `json:"more"`
}

const copiesPerPage = 30

func importDuplicates(ctx context.Context, root string, input io.Reader) (*duplicates, error) {
	reader, err := reportReader(input, "Hash Prefix", "Name", "Logical Size", "Physical Size",
		"Last Change", "Attributes", "Sampled hash")
	if err != nil {
		return nil, err
	}
	type groupKey struct {
		hash    string
		logical uint64
		sampled bool
	}
	data := &duplicates{}
	byKey := make(map[groupKey]int)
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
		path := reportPath(record[1])
		relative, err := filepath.Rel(root, path)
		if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, `..\`) {
			return nil, fmt.Errorf("WinDirStat duplicate outside scan root at row %d", line+1)
		}
		itemSize, err := readSizes(record[2], record[3])
		if err != nil {
			return nil, err
		}
		sampled, err := strconv.ParseBool(record[6])
		if err != nil || record[0] == "" {
			return nil, fmt.Errorf("invalid WinDirStat duplicate hash at row %d", line+1)
		}
		key := groupKey{strings.Clone(record[0]), itemSize.Logical, sampled}
		index, exists := byKey[key]
		if !exists {
			index = len(data.groups)
			byKey[key] = index
			data.groups = append(data.groups, duplicateGroup{Logical: itemSize.Logical, Sampled: sampled})
		}
		id := len(data.files)
		data.files = append(data.files, duplicateFile{sizes: itemSize, ID: id, Path: path, Name: filepath.Base(path)})
		data.groups[index].Files = append(data.groups[index].Files, id)
	}
	output := data.groups[:0]
	for _, group := range data.groups {
		if len(group.Files) >= 2 {
			output = append(output, group)
		}
	}
	data.groups = output
	return data, nil
}

func (d *duplicates) page(requested int) duplicatePage {
	start, end, page, pages := pageBounds(len(d.groups), 10, requested)
	result := duplicatePage{Groups: make([]duplicateGroupView, 0, end-start), Count: len(d.groups), Page: page, Pages: pages}
	for id := start; id < end; id++ {
		group := d.groups[id]
		files, _ := d.filePage(id, 1)
		view := duplicateGroupView{duplicateGroup: group, ID: id, Copies: len(group.Files), Files: files.Files}
		result.Groups = append(result.Groups, view)
	}
	return result
}

func (d *duplicates) filePage(group, requested int) (duplicateFilePage, bool) {
	if group < 0 || group >= len(d.groups) {
		return duplicateFilePage{}, false
	}
	ids := d.groups[group].Files
	start, end, page, _ := pageBounds(len(ids), copiesPerPage, requested)
	if requested > page {
		return duplicateFilePage{Files: []duplicateFile{}}, true
	}
	result := duplicateFilePage{Files: make([]duplicateFile, 0, end-start), More: end < len(ids)}
	for _, id := range ids[start:end] {
		result.Files = append(result.Files, d.files[id])
	}
	return result, true
}
