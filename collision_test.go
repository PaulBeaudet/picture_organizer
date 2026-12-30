package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestPhotosWithSameTimestamp(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	photo, err := os.ReadFile(filepath.Join("TestFiles", "OriginSamples", "test0.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	// Reuse the same EXIF timestamp without adding another binary fixture.
	for _, name := range []string{"first.jpg", "second.jpg"} {
		if err := os.WriteFile(filepath.Join(src, name), photo, 0600); err != nil {
			t.Fatal(err)
		}
	}

	scanAndMove(src+"/", dst+"/", true, "", 0)

	for _, dir := range []string{src, dst} {
		files, err := filepath.Glob(filepath.Join(dir, "*", "*", "*.jpg"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) != 2 {
			t.Fatalf("expected two distinct filenames under %s, got %v", dir, files)
		}
		for _, name := range files {
			got, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, photo) {
				t.Errorf("photo content changed in %s", name)
			}
		}
	}
}
