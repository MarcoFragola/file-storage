package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportScan(t *testing.T) {
	root := t.TempDir()
	largest := filepath.Join(root, "Fotos, 2025")
	file := filepath.Join(largest, "vídeo.mp4")
	input := fmt.Sprintf(`Name,Files,Folders,Logical Size,Physical Size,Attributes,Last Change,WinDirStat Attributes,Index
%q,2,2,106,120,,,0x30000004,0
%q,0,0,6,8,,,0x20000008,1
"%s",1,0,100,112,,,0x20000004,2
"%s",0,0,100,112,,,0x20000008,3
%q,0,0,0,0,,,0x20000004,4
`, root, filepath.Join(root, "notas.txt"), largest, file, filepath.Join(root, "Vacía"))
	// The WinDirStat CSV format writes literal backslashes in quoted paths.
	input = strings.ReplaceAll(input, `\\`, `\`)
	data, err := importScan(context.Background(), root, strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if data.summary.Files != 2 || data.summary.Folders != 2 || data.summary.Allocated != 120 {
		t.Fatalf("unexpected summary: %+v", data.summary)
	}
	view, ok := data.browse(0, true, false, false, 1)
	if !ok || len(view.Rows) != 3 || len(view.Tiles) != 2 || view.Rows[0].Path != largest {
		t.Fatalf("unexpected map: %+v", view)
	}
	found := data.search(context.Background(), "video", "files", 0, true, false, 1)
	if found.Count != 1 || found.Rows[0].Path != file || data.directoryFor(found.Rows[0].ID) != largest {
		t.Fatalf("unexpected file match: %+v", found)
	}
}

func TestOfficialWinDirStat(t *testing.T) {
	engine := os.Getenv("FILESTORAGE_TEST_ENGINE")
	if engine == "" {
		t.Skip("set FILESTORAGE_TEST_ENGINE to the official WinDirStat 2.9.3 x64 executable")
	}
	root := t.TempDir()
	folder := filepath.Join(root, "Más grandes")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	fixture := map[string]string{
		filepath.Join(root, "original.txt"):   "ABCDEF",
		filepath.Join(folder, "copia.txt"):    "ABCDEF",
		filepath.Join(folder, "distinto.txt"): "UVWXYZ",
	}
	for name, content := range fixture {
		if err := os.WriteFile(name, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	consume := func(report string, check func(io.Reader)) error {
		output, err := os.Open(report)
		if err != nil {
			return err
		}
		defer output.Close()
		check(output)
		return nil
	}
	err := runEngine(ctx, engine, root, false, func(path string) error {
		return consume(path, func(result io.Reader) {
			data, err := importScan(ctx, root, result)
			if err != nil {
				t.Fatal(err)
			}
			if data.summary.Logical != 18 || data.summary.Files != 3 || data.summary.Folders != 1 {
				t.Fatalf("unexpected official scan: %+v", data.summary)
			}
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	err = runEngine(ctx, engine, root, true, func(path string) error {
		return consume(path, func(result io.Reader) {
			data, err := importDuplicates(ctx, root, result)
			if err != nil {
				t.Fatal(err)
			}
			duplicates := data.page(1)
			if duplicates.Count != 1 || duplicates.Groups[0].Sampled || duplicates.Groups[0].Copies != 2 {
				t.Fatalf("unexpected duplicate report: %+v", duplicates)
			}
			for _, row := range duplicates.Groups[0].Files {
				if row.Name != "original.txt" && row.Name != "copia.txt" {
					t.Fatalf("false duplicate: %+v", row)
				}
			}
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, expected := range fixture {
		if actual, err := os.ReadFile(name); err != nil || string(actual) != expected {
			t.Fatalf("scan changed %s: %q, %v", filepath.Base(name), actual, err)
		}
	}
}
