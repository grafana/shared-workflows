package changedetector

import (
	"fmt"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

func matchSinglePattern(pattern, file string) (bool, error) {
	matched, err := doublestar.Match(pattern, file)
	if err != nil {
		return false, err
	}
	if !matched && strings.HasPrefix(file, "./") && !strings.HasPrefix(pattern, "./") {
		matched, err = doublestar.Match(pattern, strings.TrimPrefix(file, "./"))
		if err != nil {
			return false, err
		}
	}
	return matched, nil
}

// MatchPaths checks if a file matches any of the include patterns
// and doesn't match any of the exclude patterns.
// Excludes can include both component-specific and global exclusions.
func MatchPaths(file string, includes, excludes []string) (bool, error) {
	for _, pattern := range excludes {
		matched, err := matchSinglePattern(pattern, file)
		if err != nil {
			return false, fmt.Errorf("invalid exclude pattern %q: %w", pattern, err)
		}
		if matched {
			return false, nil
		}
	}

	for _, pattern := range includes {
		matched, err := matchSinglePattern(pattern, file)
		if err != nil {
			return false, fmt.Errorf("invalid include pattern %q: %w", pattern, err)
		}
		if matched {
			return true, nil
		}
	}

	return false, nil
}
