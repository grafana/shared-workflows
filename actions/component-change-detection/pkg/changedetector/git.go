package changedetector

import (
	"fmt"
	"os/exec"
	"strings"
)

// GitOperations defines the git queries required by the detector.
type GitOperations interface {
	RefExists(ref string) (bool, error)
	GetCommitsBetween(from, to string) ([]string, error)
	GetFilesChangedInCommit(commit string) ([]string, error)
	NewestCommit(refs []string) (string, error)
}

type refExistsCacheEntry struct {
	exists bool
	err    error
}

type stringSliceCacheEntry struct {
	items []string
	err   error
}

type cachedGitOps struct {
	base                GitOperations
	refExistsCache      map[string]refExistsCacheEntry
	commitsBetweenCache map[string]stringSliceCacheEntry
	filesInCommitCache  map[string]stringSliceCacheEntry
}

func newCachedGitOps(base GitOperations) *cachedGitOps {
	return &cachedGitOps{
		base:                base,
		refExistsCache:      make(map[string]refExistsCacheEntry),
		commitsBetweenCache: make(map[string]stringSliceCacheEntry),
		filesInCommitCache:  make(map[string]stringSliceCacheEntry),
	}
}

func (c *cachedGitOps) RefExists(ref string) (bool, error) {
	if entry, ok := c.refExistsCache[ref]; ok {
		return entry.exists, entry.err
	}
	exists, err := c.base.RefExists(ref)
	c.refExistsCache[ref] = refExistsCacheEntry{exists: exists, err: err}
	return exists, err
}

func (c *cachedGitOps) GetCommitsBetween(from, to string) ([]string, error) {
	key := from + ".." + to
	if entry, ok := c.commitsBetweenCache[key]; ok {
		return entry.items, entry.err
	}
	commits, err := c.base.GetCommitsBetween(from, to)
	c.commitsBetweenCache[key] = stringSliceCacheEntry{items: commits, err: err}
	return commits, err
}

func (c *cachedGitOps) GetFilesChangedInCommit(commit string) ([]string, error) {
	if entry, ok := c.filesInCommitCache[commit]; ok {
		return entry.items, entry.err
	}
	files, err := c.base.GetFilesChangedInCommit(commit)
	c.filesInCommitCache[commit] = stringSliceCacheEntry{items: files, err: err}
	return files, err
}

func (c *cachedGitOps) NewestCommit(refs []string) (string, error) {
	return c.base.NewestCommit(refs)
}

// DefaultGitOps implements GitOperations by shelling out to git.
type DefaultGitOps struct{}

// NewGitOps creates a new DefaultGitOps instance.
func NewGitOps() *DefaultGitOps {
	return &DefaultGitOps{}
}

// RefExists checks whether a git ref exists in the local repository.
func (g *DefaultGitOps) RefExists(ref string) (bool, error) {
	cmd := exec.Command("git", "rev-parse", "--verify", ref)
	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if exitErr.ExitCode() == 128 || exitErr.ExitCode() == 1 {
				return false, nil
			}
		}
		return false, fmt.Errorf("failed to check if ref exists: %w", err)
	}
	return true, nil
}

// GetCommitsBetween returns commits in chronological order between from and to.
func (g *DefaultGitOps) GetCommitsBetween(from, to string) ([]string, error) {
	rangeKey := fmt.Sprintf("%s..%s", from, to)
	cmd := exec.Command("git", "rev-list", "--reverse", rangeKey)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get commits between %s and %s: %w", from, to, err)
	}

	commits := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(commits) == 1 && commits[0] == "" {
		return []string{}, nil
	}
	return commits, nil
}

// GetFilesChangedInCommit returns all file paths modified by commit.
func (g *DefaultGitOps) GetFilesChangedInCommit(commit string) ([]string, error) {
	// -m --first-parent ensures merge commits report files changed relative to the target branch.
	// --no-renames avoids reading blobs on partial clones and reports both old and new paths.
	cmd := exec.Command("git", "log", "-1", "--format=", "--name-only", "-z", "-m", "--first-parent", "--no-renames", commit)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get files changed in commit %s: %w", commit, err)
	}

	files := strings.Split(string(output), "\x00")
	result := make([]string, 0, len(files))
	for _, file := range files {
		if file != "" {
			result = append(result, file)
		}
	}
	return result, nil
}

// NewestCommit returns the most recent commit among refs.
func (g *DefaultGitOps) NewestCommit(refs []string) (string, error) {
	if len(refs) == 0 {
		return "", nil
	}
	args := append([]string{"rev-list", "-n", "1"}, refs...)
	cmd := exec.Command("git", args...)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to find newest commit: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}
