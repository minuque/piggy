package nativeui

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type gitDiffClient struct{ promptCaptureClient }

func (c *gitDiffClient) GitDiff(context.Context, string) (*gateway.GitDiff, error) {
	added, deleted := 42, 7
	return &gateway.GitDiff{Files: []gateway.GitDiffFile{{Added: &added, Deleted: &deleted}}}, nil
}

func TestHoveringTheBranchShowsItsChanges(t *testing.T) {
	wb, tt := newIdleWorkbench(t, []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "看看改动"}}},
	})
	wb.hub.Client = &gitDiffClient{}
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200}},
		WorkspaceGit:    map[string]gateway.WorkspaceGit{`G:\AICode\piggy`: {Branch: "trunk"}},
	})
	tt.Advance(time.Second)
	branch, ok := tt.Find("trunk")
	if !ok {
		t.Fatalf("the branch is not showing: %q", tt.Texts())
	}
	card := locales.ComposerGitDiffFiles(1)
	tt.MoveTo(branch.Center())
	for deadline := time.Now().Add(5 * time.Second); !tt.HasText(card); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("hovering the branch does not show its changes")
		}
		tt.Advance(20 * time.Millisecond)
	}
	shown, _ := tt.Find(card)
	input, ok := tt.Find("消息输入框")
	if !ok || shown.Y+shown.H > input.Y {
		t.Fatalf("the card at %v covers the composer at %v", shown, input)
	}
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Advance(300 * time.Millisecond)
	if tt.HasText(card) {
		t.Fatal("the changes stay after the pointer leaves")
	}
}

func hoverReceiver(e ast.Expr) (name string, hovers bool) {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Name, hovers
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				return "", hovers
			}
			hovers = hovers || sel.Sel.Name == "OnHover"
			e = sel.X
		default:
			return "", hovers
		}
	}
}

func TestIconTriggersShareTheirHover(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return walkErr
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			direct, triggers := map[string]token.Pos{}, map[string]bool{}
			ast.Inspect(decl, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.AssignStmt:
					for i, rhs := range x.Rhs {
						id, ok := x.Lhs[min(i, len(x.Lhs)-1)].(*ast.Ident)
						if _, hovers := hoverReceiver(rhs); ok && hovers {
							direct[id.Name] = rhs.Pos()
						}
					}
				case *ast.CallExpr:
					if name, hovers := hoverReceiver(x); hovers && name != "" && name != "theme" {
						direct[name] = x.Pos()
					}
					called := ""
					switch fn := x.Fun.(type) {
					case *ast.SelectorExpr:
						called = fn.Sel.Name
					case *ast.Ident:
						called = fn.Name
					}
					if len(x.Args) > 0 && (strings.Contains(called, "IconFor") || strings.Contains(called, "GlyphFor") || called == "DisclosureChevron") {
						if id, ok := x.Args[0].(*ast.Ident); ok {
							triggers[id.Name] = true
						}
					}
				}
				return true
			})
			for name, pos := range direct {
				if triggers[name] {
					t.Errorf("%s: %s 上的 OnHover 会被图标的悬停变色顶掉，改用 theme.OnHover(%s, …)", fset.Position(pos), name, name)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}
