//go:build e2e

package e2e_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/rogpeppe/go-internal/testscript"
)

func cmdAgentCheck(ts *testscript.TestScript, neg bool, args []string) {
	if len(args) != 1 {
		ts.Fatalf("usage: agent-check <dir>")
	}
	err := agentCheck(ts.MkAbs(args[0]))
	switch {
	case neg && err == nil:
		ts.Fatalf("agent-check passed, want failure")
	case neg:
		fmt.Fprintln(ts.Stderr(), err)
	case err != nil:
		ts.Fatalf("%v", err)
	}
}

func agentCheck(dir string) error {
	return errors.Join(
		checkSkillsLock(dir),
		checkGitignoreWhitelist(dir),
		checkClaudeMD(dir),
		checkSymlinks(dir),
	)
}

func checkSkillsLock(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "skills-lock.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read skills-lock.json: %w", err)
	}
	var lock struct {
		Skills map[string]json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return fmt.Errorf("parse skills-lock.json: %w", err)
	}
	var errs []error
	for name := range lock.Skills {
		if !filepath.IsLocal(name) {
			errs = append(errs, fmt.Errorf("skills-lock.json entry %q is not a plain skill name", name))
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, ".agents", "skills", name, "SKILL.md")); err != nil {
			errs = append(errs, fmt.Errorf("skills-lock.json entry %q does not resolve: %w", name, err))
		}
	}
	return errors.Join(errs...)
}

func checkGitignoreWhitelist(dir string) error {
	entries, err := os.ReadDir(filepath.Join(dir, ".claude", "skills"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read .claude/skills: %w", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		return fmt.Errorf("read .gitignore: %w", err)
	}
	lines := map[string]bool{}
	for _, l := range strings.Split(string(data), "\n") {
		lines[strings.TrimSpace(l)] = true
	}
	var errs []error
	for _, e := range entries {
		if e.Type()&fs.ModeSymlink != 0 {
			continue
		}
		if !lines["!.claude/skills/"] && !lines["!.claude/skills/"+e.Name()+"/"] {
			errs = append(errs, fmt.Errorf(".gitignore does not whitelist project skill .claude/skills/%s", e.Name()))
		}
	}
	return errors.Join(errs...)
}

func checkClaudeMD(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		return fmt.Errorf("read CLAUDE.md: %w", err)
	}
	if got := strings.TrimSpace(string(data)); got != "@AGENTS.md" {
		return fmt.Errorf("CLAUDE.md = %q, want @AGENTS.md", got)
	}
	return nil
}

func checkSymlinks(dir string) error {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", dir, err)
	}
	agents := filepath.Join(root, ".agents") + string(filepath.Separator)
	var errs []error
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if d.IsDir() && (rel == ".git" || rel == ".agents") {
			return filepath.SkipDir
		}
		if d.Type()&fs.ModeSymlink == 0 {
			return nil
		}
		target, err := filepath.EvalSymlinks(path)
		switch {
		case err != nil:
			errs = append(errs, fmt.Errorf("dangling symlink %s", rel))
		case strings.HasPrefix(target+string(filepath.Separator), agents):
			errs = append(errs, fmt.Errorf("symlink %s points into gitignored .agents/, dangling after a fresh clone", rel))
		}
		return nil
	})
	if err != nil {
		errs = append(errs, fmt.Errorf("walk %s: %w", dir, err))
	}
	return errors.Join(errs...)
}
