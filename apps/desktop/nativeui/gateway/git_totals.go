package gateway

type GitDiffTotals struct {
	Files   int
	Added   int
	Deleted int
}

func (d *GitDiff) Totals() GitDiffTotals {
	if d == nil {
		return GitDiffTotals{}
	}
	t := GitDiffTotals{Files: len(d.Files)}
	for _, f := range d.Files {
		if f.Added != nil {
			t.Added += *f.Added
		}
		if f.Deleted != nil {
			t.Deleted += *f.Deleted
		}
	}
	return t
}
