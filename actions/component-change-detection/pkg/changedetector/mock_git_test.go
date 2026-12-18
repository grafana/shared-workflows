package changedetector

// MockGitOps is an in-memory GitOperations implementation for tests.
type MockGitOps struct {
	ExistingRefs               map[string]bool
	CommitsBetween             map[string]map[string][]string
	FilesInCommit              map[string][]string
	RefExistsErr               error
	GetCommitsBetweenErr       error
	GetFilesChangedInCommitErr error
}

// RefExists returns whether ref is marked as existing in the mock.
func (m *MockGitOps) RefExists(ref string) (bool, error) {
	if m.RefExistsErr != nil {
		return false, m.RefExistsErr
	}
	if m.ExistingRefs == nil {
		return true, nil
	}
	return m.ExistingRefs[ref], nil
}

// GetCommitsBetween returns the mocked commits between from and to.
func (m *MockGitOps) GetCommitsBetween(from, to string) ([]string, error) {
	if m.GetCommitsBetweenErr != nil {
		return nil, m.GetCommitsBetweenErr
	}
	if m.CommitsBetween == nil {
		return []string{}, nil
	}
	if commits, ok := m.CommitsBetween[from][to]; ok {
		return commits, nil
	}
	return []string{}, nil
}

// GetFilesChangedInCommit returns the mocked file list for commit.
func (m *MockGitOps) GetFilesChangedInCommit(commit string) ([]string, error) {
	if m.GetFilesChangedInCommitErr != nil {
		return nil, m.GetFilesChangedInCommitErr
	}
	if m.FilesInCommit == nil {
		return []string{}, nil
	}
	if files, ok := m.FilesInCommit[commit]; ok {
		return files, nil
	}
	return []string{}, nil
}

// NewestCommit picks the newest ref based on mocked commit reachability.
func (m *MockGitOps) NewestCommit(refs []string) (string, error) {
	if len(refs) == 0 {
		return "", nil
	}
	if m.CommitsBetween != nil {
		for _, candidate := range refs {
			isNewerThanSome := false
			hasEvenNewer := false
			for _, other := range refs {
				if other == candidate {
					continue
				}
				if len(m.CommitsBetween[other][candidate]) > 0 {
					isNewerThanSome = true
				}
				if len(m.CommitsBetween[candidate][other]) > 0 {
					hasEvenNewer = true
				}
			}
			if isNewerThanSome && !hasEvenNewer {
				return candidate, nil
			}
		}

		for _, candidate := range refs {
			for _, other := range refs {
				if other == candidate {
					continue
				}
				for _, commits := range m.CommitsBetween[other] {
					for _, commit := range commits {
						if commit == candidate {
							return candidate, nil
						}
					}
				}
			}
		}
	}

	for _, ref := range refs {
		if m.ExistingRefs == nil || m.ExistingRefs[ref] {
			return ref, nil
		}
	}
	return refs[0], nil
}
