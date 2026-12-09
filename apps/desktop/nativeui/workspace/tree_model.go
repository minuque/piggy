package workspace

import (
	"path"
	"sort"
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
	Guides   []bool
}

type FileTreeNode struct {
	Path     string
	Name     string
	IsDir    bool
	Children []*FileTreeNode
	Guides   []bool
}

func filterGitFiles(files []gateway.GitDiffFile, query string) []gateway.GitDiffFile {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return files
	}
	out := make([]gateway.GitDiffFile, 0, len(files))
	for _, f := range files {
		if strings.Contains(strings.ToLower(f.Path), q) {
			out = append(out, f)
		}
	}
	return out
}

func buildGitTree(files []gateway.GitDiffFile, query string) []*GitTreeNode {
	filtered := filterGitFiles(files, query)
	root := &GitTreeNode{IsDir: true}
	dirs := map[string]*GitTreeNode{"": root}

	for i := range filtered {
		f := filtered[i]
		clean := strings.TrimPrefix(strings.ReplaceAll(f.Path, "\\", "/"), "./")
		parts := strings.Split(clean, "/")
		parentPath := ""
		for j := 0; j < len(parts)-1; j++ {
			seg := parts[j]
			dirPath := seg
			if parentPath != "" {
				dirPath = parentPath + "/" + seg
			}
			node, ok := dirs[dirPath]
			if !ok {
				node = &GitTreeNode{
					Key:   "d:" + dirPath,
					Name:  seg,
					Path:  dirPath,
					IsDir: true,
				}
				dirs[dirPath] = node
				dirs[parentPath].Children = append(dirs[parentPath].Children, node)
			}
			parentPath = dirPath
		}
		fileCopy := f
		leaf := &GitTreeNode{
			Key:   "f:" + f.Path,
			Name:  parts[len(parts)-1],
			Path:  f.Path,
			IsDir: false,
			File:  &fileCopy,
		}
		dirs[parentPath].Children = append(dirs[parentPath].Children, leaf)
	}

	sortAndCompactGitTree(root)
	assignGitGuides(root.Children, nil, true)
	return root.Children
}

func childGuides(parent []bool, isRoot, hasNext bool) []bool {
	if isRoot {
		return nil
	}
	return append(append(make([]bool, 0, len(parent)+1), parent...), hasNext)
}

func assignGitGuides(nodes []*GitTreeNode, parent []bool, isRoot bool) {
	for i, n := range nodes {
		n.Guides = childGuides(parent, isRoot, i < len(nodes)-1)
		assignGitGuides(n.Children, n.Guides, false)
	}
}

func sortAndCompactGitTree(node *GitTreeNode) {
	for _, child := range node.Children {
		if child.IsDir {
			sortAndCompactGitTree(child)
		}
	}
	sort.Slice(node.Children, func(i, j int) bool {
		a, b := node.Children[i], node.Children[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	for i, child := range node.Children {
		for child.IsDir && len(child.Children) == 1 && child.Children[0].IsDir {
			next := child.Children[0]
			child.Name = child.Name + "/" + next.Name
			child.Path = next.Path
			child.Key = next.Key
			child.Children = next.Children
		}
		node.Children[i] = child
	}
}

func (s *State) buildFileTreeRoots() []*FileTreeNode {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buildFileTreeLevel(".", nil, true)
}

func (s *State) buildFileTreeLevel(dirPath string, parent []bool, isRoot bool) []*FileTreeNode {
	entries, ok := s.dirCache[dirPath]
	if !ok {
		return nil
	}
	nodes := make([]*FileTreeNode, 0, len(entries))
	for i, e := range entries {
		childPath := e.Name
		if dirPath != "" && dirPath != "." {
			childPath = dirPath + "/" + e.Name
		}
		isDir := e.Kind == "directory"
		n := &FileTreeNode{
			Path:   childPath,
			Name:   e.Name,
			IsDir:  isDir,
			Guides: childGuides(parent, isRoot, i < len(entries)-1),
		}
		if isDir {
			if sub := s.buildFileTreeLevel(childPath, n.Guides, false); sub != nil {
				n.Children = sub
			} else {
				n.Children = []*FileTreeNode{}
			}
		}
		nodes = append(nodes, n)
	}
	return nodes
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
