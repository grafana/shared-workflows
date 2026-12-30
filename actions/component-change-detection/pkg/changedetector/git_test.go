package changedetector

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNewGitOps(t *testing.T) {
	ops := NewGitOps()
	if ops == nil {
		t.Error("NewGitOps() returned nil")
	}
	var _ GitOperations = (*DefaultGitOps)(nil)
}

func TestRefExists_InvalidRef(t *testing.T) {
	ops := NewGitOps()
	exists, err := ops.RefExists("this-is-definitely-not-a-valid-ref-12345678901234567890")
	if err != nil {
		return
	}
	if exists {
		t.Error("RefExists() should return false for invalid ref")
	}
}

func TestGetFilesChangedInCommit_MergeCommit(t *testing.T) {
	dir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	writeFile := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	runGit("init", "-b", "main")
	writeFile("base.txt", "v1\n")
	runGit("add", "base.txt")
	runGit("commit", "-m", "initial")
	rootSHA := runGit("rev-parse", "HEAD")

	runGit("checkout", "-b", "feature")
	writeFile("feature.txt", "from feature\n")
	runGit("add", "feature.txt")
	runGit("commit", "-m", "feature commit")

	runGit("checkout", "main")
	writeFile("main-only.txt", "from main\n")
	runGit("add", "main-only.txt")
	runGit("commit", "-m", "main commit")

	runGit("merge", "--no-ff", "--no-commit", "feature")
	writeFile("merge-resolution.txt", "resolved\n")
	runGit("add", "merge-resolution.txt")
	runGit("commit", "-m", "merge feature")
	mergeSHA := runGit("rev-parse", "HEAD")

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	ops := NewGitOps()
	rootFiles, err := ops.GetFilesChangedInCommit(rootSHA)
	if err != nil {
		t.Fatalf("GetFilesChangedInCommit(%s): %v", rootSHA, err)
	}
	if !slices.Equal(rootFiles, []string{"base.txt"}) {
		t.Errorf("expected [base.txt] for root commit, got %v", rootFiles)
	}

	files, err := ops.GetFilesChangedInCommit(mergeSHA)
	if err != nil {
		t.Fatalf("GetFilesChangedInCommit(%s): %v", mergeSHA, err)
	}
	if !slices.Contains(files, "feature.txt") || !slices.Contains(files, "merge-resolution.txt") {
		t.Errorf("expected feature.txt and merge-resolution.txt in merge diff, got %v", files)
	}
	if slices.Contains(files, "main-only.txt") {
		t.Errorf("did not expect main-only.txt in first-parent merge diff, got %v", files)
	}

	runGit("mv", "base.txt", "renamed.txt")
	runGit("commit", "-m", "rename file")
	renameSHA := runGit("rev-parse", "HEAD")

	renamedFiles, err := ops.GetFilesChangedInCommit(renameSHA)
	if err != nil {
		t.Fatalf("GetFilesChangedInCommit(%s): %v", renameSHA, err)
	}
	if !slices.Contains(renamedFiles, "base.txt") || !slices.Contains(renamedFiles, "renamed.txt") {
		t.Errorf("expected both old and new paths on rename, got %v", renamedFiles)
	}
}
