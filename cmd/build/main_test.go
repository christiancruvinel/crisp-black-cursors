package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"cursorkit/art"
	"cursorkit/scheme"
)

// The art draws exactly the roles a scheme sets, in their order, and none of
// Windows' own; and no file it ships is one the installers delete as retired.
func TestArtMatchesTheScheme(t *testing.T) {
	var drawn, want []string
	for _, c := range art.Set {
		drawn = append(drawn, c.Role)
		if slices.Contains(retired, c.File) {
			t.Errorf("%s: %s is shipped and also retired, so install would copy it and delete it", c.Role, c.File)
		}
	}
	for _, r := range scheme.Roles {
		want = append(want, r.Reg)
	}
	if !slices.Equal(drawn, want) {
		t.Errorf("art draws %v, the scheme sets %v", drawn, want)
	}
	if len(retired) == 0 {
		t.Error("no retired files: installs from earlier versions keep location.cur and person.cur")
	}
}

func TestWriteSums(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.zip"), filepath.Join(dir, "b c.zip")
	os.WriteFile(a, []byte("abc"), 0o644)
	os.WriteFile(b, nil, 0o644)
	sums := filepath.Join(dir, "SHA256SUMS.txt")
	if err := writeSums(sums, a, b); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(sums)
	// The SHA-256s of "abc" and of nothing, as sha256sum prints them.
	want := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  a.zip\n" +
		"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855  b c.zip\n"
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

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
