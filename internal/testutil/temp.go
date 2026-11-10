package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Dir(t *testing.T) string {
	t.Helper()
	root, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	for {
		if _, e = os.Stat(filepath.Join(root, "VERSION")); e == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("project root not found")
		}
		root = parent
	}
	base := filepath.Join(root, "work", "tests")
	if e = os.MkdirAll(base, 0700); e != nil {
		t.Fatal(e)
	}
	dir, e := os.MkdirTemp(base, "case-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		absolute, _ := filepath.Abs(dir)
		rel, e := filepath.Rel(base, absolute)
		if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			t.Errorf("unsafe test cleanup path")
			return
		}
		if e = os.RemoveAll(absolute); e != nil {
			t.Errorf("cleanup: %v", e)
		}
	})
	return dir
}
