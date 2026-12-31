package composer

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	slashExact = iota
	slashPrefix
	slashWordPrefix
	slashContains
	slashInitials
	slashKindPrefix
	slashDescription
)

const skillPrefix = "skill:"

type slashMatch struct {
	item MenuItem
	rank int
}

func isSlashBoundary(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

func wordPrefixIndex(text, q string) int {
	prev := ' '
	for i, r := range text {
		if isSlashBoundary(prev) && strings.HasPrefix(text[i:], q) {
			return i
		}
		prev = r
	}
	return -1
}

func initialsFrom(name, q string, adjacent bool, prev rune) bool {
	if q == "" {
		return true
	}
	want, size := utf8.DecodeRuneInString(q)
	for i, r := range name {
		if r == want && (isSlashBoundary(prev) || (i == 0 && adjacent)) && initialsFrom(name[i+utf8.RuneLen(r):], q[size:], true, r) {
			return true
		}
		prev = r
	}
	return false
}

func nameRank(name, q string) (int, bool) {
	switch {
	case name == q:
		return slashExact, true
	case strings.HasPrefix(name, q):
		return slashPrefix, true
	case wordPrefixIndex(name, q) >= 0:
		return slashWordPrefix, true
	case strings.Contains(name, q):
		return slashContains, true
	case utf8.RuneCountInString(q) > 1 && initialsFrom(name, q, false, ' '):
		return slashInitials, true
	}
	return 0, false
}

func describes(detail, q string) bool {
	first, _ := utf8.DecodeRuneInString(q)
	if first < utf8.RuneSelf {
		return wordPrefixIndex(detail, q) >= 0
	}
	return strings.Contains(detail, q)
}

func slashRank(it MenuItem, q string) (int, bool) {
	name := strings.ToLower(it.Name)
	if it.Kind == "skill" {
		bare := strings.TrimPrefix(name, skillPrefix)
		if rank, ok := nameRank(bare, strings.TrimPrefix(q, skillPrefix)); ok {
			return rank, true
		}
		if strings.HasPrefix(skillPrefix, q) {
			return slashKindPrefix, true
		}
	} else if rank, ok := nameRank(name, q); ok {
		return rank, true
	}
	if describes(strings.ToLower(it.Detail), q) {
		return slashDescription, true
	}
	return 0, false
}

type slashGroup struct {
	key, title string
	items      []MenuItem
}

func rankSlashGroups(groups []slashGroup, q string) []MenuItem {
	matched := make([][]slashMatch, len(groups))
	seen := make(map[string]bool)
	byName := false
	for i, g := range groups {
		for _, it := range g.items {
			if seen[it.Name] {
				continue
			}
			rank := slashExact
			if q != "" {
				var ok bool
				if rank, ok = slashRank(it, q); !ok {
					continue
				}
			}
			seen[it.Name] = true
			byName = byName || rank < slashDescription
			it.Query = q
			matched[i] = append(matched[i], slashMatch{item: it, rank: rank})
		}
	}

	order := make([]int, 0, len(groups))
	for i := range matched {
		if byName {
			matched[i] = slices.DeleteFunc(matched[i], func(m slashMatch) bool { return m.rank == slashDescription })
		}
		if q != "" {
			slices.SortStableFunc(matched[i], func(a, b slashMatch) int {
				return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(len(a.item.Name), len(b.item.Name)))
			})
		}
		if len(matched[i]) > 0 {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(matched[a][0].rank, matched[b][0].rank) })

	var out []MenuItem
	for _, i := range order {
		out = append(out, MenuItem{Key: groups[i].key, Header: true, Name: groups[i].title})
		for _, m := range matched[i] {
			out = append(out, m.item)
		}
	}
	return out
}
