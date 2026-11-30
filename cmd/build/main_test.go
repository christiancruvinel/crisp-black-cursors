package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteZip(t *testing.T) {
	dir := t.TempDir()
	want := map[string]string{
		"pointer.cur":          "cursor bytes",
		"Install Test.cmd":     "@echo off\r\n",
		"How to install.txt":   "Extract first.\r\n",
		"not in the names.txt": "left out",
	}
	for n, s := range want {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	names := []string{"pointer.cur", "Install Test.cmd", "How to install.txt"}
	path := filepath.Join(t.TempDir(), "Test.zip")
	if err := writeZip(path, dir, names, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}

	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	if len(zr.File) != len(names) {
		t.Fatalf("%d entries, want %d", len(zr.File), len(names))
	}
	// The files sit at the top level: Extract All adds the folder.
	for i, f := range zr.File {
		if f.Name != names[i] {
			t.Errorf("entry %d is %q, want %q", i, f.Name, names[i])
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want[names[i]] {
			t.Errorf("%s holds %q", f.Name, got)
		}
	}

	if err := writeZip(path, dir, []string{"missing.cur"}, time.Now()); err == nil {
		t.Error("a missing file was not an error")
	}
}
