package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSweepOrphanedUploadFiles(t *testing.T) {
	root := t.TempDir()
	keep := strings.Repeat("a", 64)
	orphan := "aaa" + strings.Repeat("b", 61)
	last := strings.Repeat("c", 64)
	put := func(prefix, name string) string {
		t.Helper()
		dir := filepath.Join(root, prefix)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	keepPath := put("aaa", keep)
	orphanPath := put("aaa", orphan)
	lastPath := put("ccc", last)
	unknown := put("ddd", "unknown.txt")
	wrongPrefix := put("ddd", strings.Repeat("e", 64))
	empty := filepath.Join(root, "fff")
	if err := os.Mkdir(empty, 0o700); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := sweepOrphanedUploadFiles(root, map[string]struct{}{keep: {}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{keepPath, unknown, wrongPrefix} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected to preserve %s: %v", path, err)
		}
	}
	for _, path := range []string{orphanPath, lastPath, filepath.Dir(lastPath), empty} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("expected to remove %s: %v", path, err)
		}
	}
	if err := removeEncryptedUploadFile(keepPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(keepPath)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected empty hash directory to be removed: %v", err)
	}
}
