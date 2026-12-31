// SPDX-FileCopyrightText: (c) 2026 Rafal Zajac
// SPDX-License-Identifier: MIT

package install

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ctx42/testing/pkg/tester"

	gmt "github.com/ctx42/gomake/internal/cli/clitest"
)

// goListDir returns the single trimmed line printed by `go list` with args,
// failing the test on error.
func goListDir(t tester.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"list"}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

// copyTree recursively copies src into dst, skipping .git and the dist tree. In
// a git worktree .git is a file naming the real repository: with a copy of it,
// git commands run in dst would change that repository.
func copyTree(t tester.T, src, dst string) {
	t.Helper()
	walk := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if d.Name() == ".git" && !d.IsDir() {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || rel == "dist" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	}
	if err := filepath.WalkDir(src, walk); err != nil {
		t.Fatalf("copy tree: %v", err)
	}
}

// goModEdit runs `go mod edit` with args in dir, failing the test on error.
func goModEdit(t tester.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", append([]string{"mod", "edit"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go mod edit %v: %v: %s", args, err, out)
	}
}

// runBin runs bin with args in a fresh empty directory and returns its combined
// output, failing the test on a non-zero exit. The binary gets the fixed test
// environment, so the developer's gomake settings cannot change its output.
func runBin(t tester.T, bin string, args ...string) string {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = t.TempDir()
	cmd.Env = gmt.TestEnv(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run %s %v: %v: %s", bin, args, err, out)
	}
	return string(out)
}

// gitCommit makes dir a git repository holding all its files in one commit,
// tagged with tag unless it is empty. It skips the test when git is not in
// PATH. The user and system git configuration are ignored, so hooks or
// signing settings cannot interfere.
func gitCommit(t tester.T, dir, tag string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	cmds := [][]string{
		{"init", "-q"},
		{"add", "-A"},
		{"commit", "-q", "-m", "test"},
	}
	if tag != "" {
		cmds = append(cmds, []string{"tag", tag})
	}
	for _, args := range cmds {
		gitRun(t, dir, args...)
	}
}

// gitRun runs git with args in dir, ignoring the user and system git
// configuration, and returns its output, failing the test on error.
func gitRun(t tester.T, dir string, args ...string) string {
	t.Helper()
	cfg := []string{"-c", "user.name=test", "-c", "user.email=test@test"}
	cmd := exec.Command("git", append(cfg, args...)...)
	cmd.Dir = dir
	cmd.Env = append(
		os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return string(out)
}
