package terminalpanel

import "testing"

const pwshPath = `C:\Program Files\PowerShell\7\pwsh.exe`

func addPane(s *State, id string) *Pane {
	p := &Pane{ID: id, SessionID: "s1", Title: "shell", autoTitle: "shell"}
	s.panes["s1"] = append(s.panes["s1"], p)
	return p
}

func TestProgramPathTitlesBecomeNumberedNames(t *testing.T) {
	s := NewState()
	a, b, c := addPane(s, "a"), addPane(s, "b"), addPane(s, "c")
	for _, p := range []*Pane{a, b, c} {
		s.setProgramTitle(p, pwshPath)
	}
	if a.Title != "pwsh" || b.Title != "pwsh 2" || c.Title != "pwsh 3" || b.ProgramPath != pwshPath {
		t.Fatalf("titles = %q %q %q", a.Title, b.Title, c.Title)
	}
	s.panes["s1"] = []*Pane{b, c}
	s.setProgramTitle(c, "vim notes.md")
	if c.Title != "vim notes.md" {
		t.Fatalf("程序自己设的标题要原样显示，got %q", c.Title)
	}
	s.setProgramTitle(c, pwshPath)
	if b.Title != "pwsh 2" || c.Title != "pwsh 3" {
		t.Fatalf("关掉别的终端或退出程序后编号不能变，got %q %q", b.Title, c.Title)
	}
}

func TestRenamedTabKeepsItsNameUntilCleared(t *testing.T) {
	s := NewState()
	p := addPane(s, "a")
	s.setProgramTitle(p, pwshPath)
	s.RenameTab("s1", "a", " 后端 ")
	s.setProgramTitle(p, "npm run dev")
	if p.Title != "后端" {
		t.Fatalf("手动起的名字不能被程序标题覆盖，got %q", p.Title)
	}
	s.RenameTab("s1", "a", "")
	if p.Title != "npm run dev" {
		t.Fatalf("清空名字要恢复自动标题，got %q", p.Title)
	}
}

func TestProgramNameOnlyMatchesExecutablePaths(t *testing.T) {
	for title, want := range map[string]string{
		pwshPath:                             "pwsh",
		`C:\Windows\System32\cmd.EXE`:        "cmd",
		`C:\Windows\System32\cmd.exe - ping`: "",
		"~/src/piggy":                        "",
		"pwsh.exe":                           "",
		"vim":                                "",
	} {
		if got := programName(title); got != want {
			t.Errorf("programName(%q) = %q, want %q", title, got, want)
		}
	}
}
