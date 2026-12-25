package workspace

import (
	"path"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type GitTreeNode struct {
	Key      string
	Name     string
	Path     string
	IsDir    bool
	File     *gateway.GitDiffFile
	Children []*GitTreeNode
	search   string
}

type FileTreeNode struct {
	Path    string
	Name    string
	IsDir   bool
	Ignored bool
}

type gitIndex struct {
	diff *gateway.GitDiff
	text []string
	tree *GitTreeNode
}

func (s *State) gitIndexOf(diff *gateway.GitDiff) *gitIndex {
	if s.gitIndex == nil || s.gitIndex.diff != diff {
		s.gitIndex = newGitIndex(diff)
	}
	return s.gitIndex
}

func newGitIndex(diff *gateway.GitDiff) *gitIndex {
	x := &gitIndex{diff: diff, tree: &GitTreeNode{IsDir: true}}
	if diff == nil {
		return x
	}
	x.text = make([]string, len(diff.Files))
	dirs := map[string]*GitTreeNode{"": x.tree}
	var dirOf func(dirPath string) *GitTreeNode
	dirOf = func(dirPath string) *GitTreeNode {
		if node, ok := dirs[dirPath]; ok {
			return node
		}
		cut := strings.LastIndexByte(dirPath, '/')
		node := &GitTreeNode{Key: "d:" + dirPath, Name: dirPath[cut+1:], Path: dirPath, IsDir: true}
		dirs[dirPath] = node
		parent := dirOf(dirPath[:max(cut, 0)])
		parent.Children = append(parent.Children, node)
		return node
	}
	for i := range diff.Files {
		f := &diff.Files[i]
		x.text[i] = strings.ToLower(f.Path)
		clean := strings.TrimPrefix(strings.ReplaceAll(f.Path, "\\", "/"), "./")
		cut := strings.LastIndexByte(clean, '/')
		parent := dirOf(clean[:max(cut, 0)])
		parent.Children = append(parent.Children, &GitTreeNode{
			Key:    "f:" + f.Path,
			Name:   clean[cut+1:],
			Path:   f.Path,
			File:   f,
			search: x.text[i],
		})
	}
	sortGitTree(x.tree)
	return x
}

func sortGitTree(node *GitTreeNode) {
	type named struct {
		node *GitTreeNode
		name string
	}
	order := make([]named, len(node.Children))
	for i, child := range node.Children {
		order[i] = named{child, strings.ToLower(child.Name)}
		sortGitTree(child)
	}
	slices.SortStableFunc(order, func(a, b named) int {
		if a.node.IsDir != b.node.IsDir {
			if a.node.IsDir {
				return -1
			}
			return 1
		}
		return strings.Compare(a.name, b.name)
	})
	for i := range order {
		node.Children[i] = order[i].node
	}
}

func searchText(query string) string {
	return strings.ToLower(strings.TrimSpace(query))
}

func (x *gitIndex) files(query string) []gateway.GitDiffFile {
	if x.diff == nil {
		return nil
	}
	q := searchText(query)
	if q == "" {
		return x.diff.Files
	}
	var out []gateway.GitDiffFile
	for i, text := range x.text {
		if strings.Contains(text, q) {
			out = append(out, x.diff.Files[i])
		}
	}
	return out
}

func (x *gitIndex) roots(query string) []*GitTreeNode {
	return x.tree.visible(searchText(query))
}

func (n *GitTreeNode) visible(q string) []*GitTreeNode {
	out := make([]*GitTreeNode, 0, len(n.Children))
	for _, child := range n.Children {
		if !child.IsDir {
			if q == "" || strings.Contains(child.search, q) {
				out = append(out, child)
			}
			continue
		}
		kids := child.visible(q)
		if len(kids) == 0 {
			continue
		}
		dir := *child
		dir.Children = kids
		if len(kids) == 1 && kids[0].IsDir {
			dir = *kids[0]
			dir.Name = child.Name + "/" + dir.Name
		}
		out = append(out, &dir)
	}
	return out
}

func (s *State) setDir(dirPath string, entries []gateway.DirectoryEntry) {
	nodes := make([]*FileTreeNode, 0, len(entries))
	for _, e := range entries {
		childPath := e.Name
		if dirPath != "." {
			childPath = dirPath + "/" + e.Name
		}
		nodes = append(nodes, &FileTreeNode{Path: childPath, Name: e.Name, IsDir: e.Kind == "directory", Ignored: e.Ignored})
	}
	s.dirNodes[dirPath] = nodes
}

func (s *State) nodesIn(dirPath string) []*FileTreeNode {
	s.mu.Lock()
	defer s.mu.Unlock()
	if nodes := s.dirNodes[dirPath]; nodes != nil {
		return nodes
	}
	return []*FileTreeNode{}
}

func splitDirBase(p string) (string, string) {
	clean := strings.ReplaceAll(p, "\\", "/")
	dir := path.Dir(clean)
	base := path.Base(clean)
	if dir == "." {
		dir = ""
	}
	return dir, base
}
