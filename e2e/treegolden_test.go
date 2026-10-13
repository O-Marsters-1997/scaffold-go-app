//go:build e2e

package e2e_test

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rogpeppe/go-internal/testscript"
)

func cmdTreeGolden(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 2 {
		ts.Fatalf("usage: tree-golden <dir> testdata/golden/<preset>")
	}
	got := ts.MkAbs(args[0])
	golden := filepath.Join(pkgDir, args[1])
	if *update {
		if err := os.RemoveAll(golden); err != nil {
			ts.Fatalf("clear golden: %v", err)
		}
		if err := copyTree(got, golden); err != nil {
			ts.Fatalf("update golden: %v", err)
		}
		return
	}
	if err := diffTrees(golden, got); err != nil {
		ts.Fatalf("%v", err)
	}
}

func listTree(root string) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = path
		return nil
	})
	return files, err
}

func diffTrees(want, got string) error {
	wantFiles, err := listTree(want)
	if err != nil {
		return fmt.Errorf("read golden tree: %w", err)
	}
	gotFiles, err := listTree(got)
	if err != nil {
		return fmt.Errorf("read generated tree: %w", err)
	}
	var diffs []string
	for rel, wp := range wantFiles {
		gp, ok := gotFiles[rel]
		if !ok {
			diffs = append(diffs, "missing: "+rel)
			continue
		}
		wb, err := os.ReadFile(wp)
		if err != nil {
			return fmt.Errorf("read golden %s: %w", rel, err)
		}
		gb, err := os.ReadFile(gp)
		if err != nil {
			return fmt.Errorf("read generated %s: %w", rel, err)
		}
		if !bytes.Equal(wb, gb) {
			diffs = append(diffs, "changed: "+rel)
		}
		if isExec(wp) != isExec(gp) {
			diffs = append(diffs, "mode changed: "+rel)
		}
	}
	for rel := range gotFiles {
		if _, ok := wantFiles[rel]; !ok {
			diffs = append(diffs, "unexpected: "+rel)
		}
	}
	if len(diffs) == 0 {
		return nil
	}
	slices.Sort(diffs)
	return errors.New("generated tree differs from golden (rerun with -update and review the diff):\n  " + strings.Join(diffs, "\n  "))
}

func copyTree(src, dst string) error {
	files, err := listTree(src)
	if err != nil {
		return err
	}
	for rel, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if isExec(path) {
			mode = 0o755
		}
		if err := os.WriteFile(out, data, mode); err != nil {
			return err
		}
		if err := os.Chmod(out, mode); err != nil {
			return err
		}
	}
	return nil
}

func isExec(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode()&0o111 != 0
}
