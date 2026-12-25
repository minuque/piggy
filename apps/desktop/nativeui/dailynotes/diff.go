package dailynotes

import "slices"

const maxDiffSteps = 1500

type hunk struct {
	a0, a1 int
	b0, b1 int
}

func diff[K comparable](a, b []K) []hunk {
	head := 0
	for head < len(a) && head < len(b) && a[head] == b[head] {
		head++
	}
	endA, endB := len(a), len(b)
	for endA > head && endB > head && a[endA-1] == b[endB-1] {
		endA--
		endB--
	}
	if head == endA && head == endB {
		return nil
	}
	var out []hunk
	for _, h := range splitEven(matchGaps(a[head:endA], b[head:endB])) {
		out = append(out, hunk{h.a0 + head, h.a1 + head, h.b0 + head, h.b1 + head})
	}
	return out
}

func splitEven(hunks []hunk) []hunk {
	var out []hunk
	for _, h := range hunks {
		n := h.a1 - h.a0
		if n != h.b1-h.b0 || n < 2 {
			out = append(out, h)
			continue
		}
		for i := range n {
			out = append(out, hunk{h.a0 + i, h.a0 + i + 1, h.b0 + i, h.b0 + i + 1})
		}
	}
	return out
}

func matchGaps[K comparable](a, b []K) []hunk {
	n, m := len(a), len(b)
	whole := []hunk{{0, n, 0, m}}
	if n == 0 || m == 0 {
		return whole
	}
	limit := min(n+m, maxDiffSteps)
	reach := make([]int, 2*limit+3)
	mid := limit + 1
	var trace [][]int
	for d := 0; d <= limit; d++ {
		trace = append(trace, slices.Clone(reach[mid-d-1:mid+d+2]))
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || k != d && reach[mid+k-1] < reach[mid+k+1] {
				x = reach[mid+k+1]
			} else {
				x = reach[mid+k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			reach[mid+k] = x
			if x >= n && y >= m {
				return backtrack(trace, n, m)
			}
		}
	}
	return whole
}

func backtrack(trace [][]int, x, y int) []hunk {
	var out []hunk
	add := func(x0, x1, y0, y1 int) {
		if last := len(out) - 1; last >= 0 && out[last].a0 == x1 && out[last].b0 == y1 {
			out[last].a0, out[last].b0 = x0, y0
			return
		}
		out = append(out, hunk{x0, x1, y0, y1})
	}
	for d := len(trace) - 1; d > 0; d-- {
		reach := trace[d]
		at := func(k int) int { return reach[k+d+1] }
		k := x - y
		down := k == -d || k != d && at(k-1) < at(k+1)
		prev := k - 1
		if down {
			prev = k + 1
		}
		px := at(prev)
		py := px - prev
		if down {
			add(px, px, py, py+1)
		} else {
			add(px, px+1, py, py)
		}
		x, y = px, py
	}
	slices.Reverse(out)
	return out
}

type change struct {
	at, end  int
	from, to int
	conflict bool
}

func rebase[K comparable](base, ours, theirs []K) []change {
	mine, other := diff(base, ours), diff(base, theirs)
	var out []change
	for _, t := range other {
		shift, clash, same := 0, -1, false
		for _, o := range mine {
			switch {
			case o.a0 == t.a0 && o.a1 == t.a1 && slices.Equal(ours[o.b0:o.b1], theirs[t.b0:t.b1]):
				same = true
			case o.a0 < t.a1 && t.a0 < o.a1:
				clash = max(clash, o.b1)
			case o.a1 <= t.a0:
				shift += (o.b1 - o.b0) - (o.a1 - o.a0)
			}
		}
		switch {
		case same:
		case clash >= 0:
			out = append(out, change{at: clash, end: clash, from: t.b0, to: t.b1, conflict: true})
		default:
			out = append(out, change{at: t.a0 + shift, end: t.a1 + shift, from: t.b0, to: t.b1})
		}
	}
	return out
}
