package ui

import "slices"

func changeStarts(lines []patchLine) []int {
	var starts []int
	changing := false
	for i, line := range lines {
		switch line.kind {
		case '+', '-':
			if !changing {
				starts = append(starts, i)
			}
			changing = true
		case ' ', '@':
			changing = false
		}
	}
	return starts
}

func (m *model) move(delta int) {
	if !m.showDiff {
		m.cursor = max(0, min(len(m.rows)-1, m.cursor+delta))
		return
	}
	scroll := max(0, min(m.scroll+delta, len(m.patch.lines)-max(1, m.height-2)))
	if scroll != m.scroll {
		m.scroll = scroll
		m.active = -1
	}
}

func (m *model) jump(index int) {
	if index < 0 || index >= len(m.patch.changes) {
		return
	}
	m.active = index
	m.scroll = m.patch.changes[index] - m.contextRows()
	m.offset = 0
}

func (m *model) contextRows() int {
	return min(3, max(0, (m.height-3)/3))
}

func (m *model) nextChange(delta int) {
	if m.active >= 0 {
		m.jump(m.active + delta)
		return
	}
	index, exact := slices.BinarySearch(m.patch.changes, m.scroll+m.contextRows())
	if delta < 0 {
		index--
	} else if exact {
		index++
	}
	m.jump(index)
}
