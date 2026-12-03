package ui

import (
	"strings"

	"github.com/egoist/mygo/transfer"
)

func (rt *engine) textSelectionList(scope uint64) *listFrame {
	if s := rt.states[scope]; s != nil && s.list != nil && s.list.CopyText != nil {
		return &s.list.frame
	}
	return nil
}

func (rt *engine) copyListTextSelection(list *listFrame) {
	t := rt.selection
	first, last := 0, list.n-1
	var boundaries map[int][]SelectedText
	if !t.all {
		a, b, selected := rt.textSelectionBounds()
		if !selected {
			return
		}
		start, ok := list.s.rowForElement(list.e, list.n, a.id)
		end, found := list.s.rowForElement(list.e, list.n, b.id)
		if !ok || !found {
			return
		}
		first, last = start, end
		boundaries = make(map[int][]SelectedText, 2)
		for _, part := range rt.selectedTexts(t.scope) {
			if row, ok := list.s.rowForElement(list.e, list.n, part.ID); ok && (row == first || row == last) {
				boundaries[row] = append(boundaries[row], part)
			}
		}
	}
	var out strings.Builder
	for row := first; row <= last; row++ {
		text := ""
		if parts := boundaries[row]; len(parts) > 0 {
			text = rt.formatListText(parts, t.scope)
		} else if t.all || row != first && row != last {
			text = list.s.CopyText(row)
		}
		if text == "" {
			continue
		}
		if out.Len() > 0 {
			out.WriteString("\n\n")
		}
		out.WriteString(text)
	}
	if out.Len() > 0 {
		rt.host.writeClipboard(out.String())
	}
}

func (rt *engine) listTextFormatter(id, scope uint64) *state {
	for s := rt.states[id]; s != nil && s.id != scope; s = rt.states[s.parent] {
		if s.copyData != nil {
			return s
		}
	}
	return nil
}

func (rt *engine) formatListText(parts []SelectedText, scope uint64) string {
	var out strings.Builder
	for len(parts) > 0 {
		formatter := rt.listTextFormatter(parts[0].ID, scope)
		end := 1
		for end < len(parts) && rt.listTextFormatter(parts[end].ID, scope) == formatter {
			end++
		}
		if formatter != nil {
			if text, err := formatter.copyData(parts[:end]).Read(transfer.Text); err == nil {
				if out.Len() > 0 {
					out.WriteByte('\n')
				}
				out.Write(text)
			}
		}
		parts = parts[end:]
	}
	return out.String()
}
