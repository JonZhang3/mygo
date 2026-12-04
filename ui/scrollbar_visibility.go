package ui

import "time"

// ScrollbarVisibility tracks the desktop visibility policy for one viewport.
// Its zero value is ready for use. Update it during painting.
type ScrollbarVisibility struct {
	mode        ScrollbarMode
	seen, shown bool
	x, y        float64
	until       time.Time
}

// Update reports whether to draw a scrollbar for the current offset.
// hovered and keep apply to the default toolkit policy. A drag keeps the
// scrollbar visible in any mode.
func (v *ScrollbarVisibility) Update(p *Painter, x, y float64, hovered, dragging, keep bool) bool {
	mode := p.Preferences().ScrollbarMode
	if v.mode != mode {
		v.until = time.Time{}
	}
	switch mode {
	case ScrollbarAlways:
		v.shown = true
	case ScrollbarWhenScrolling:
		now := p.Now()
		if dragging || v.seen && v.mode == mode && (v.x != x || v.y != y) {
			v.until = now.Add(650 * time.Millisecond)
		}
		remaining := v.until.Sub(now)
		v.shown = remaining > 0
		if v.shown {
			p.After(remaining)
		}
	default:
		v.shown = hovered || dragging || keep
	}
	v.mode, v.seen, v.x, v.y = mode, true, x, y
	return v.shown
}

// AcceptsInput reports whether the scrollbar can take a pointer press.
// Under the default policy a press over the bar also works on pointer entry.
func (v *ScrollbarVisibility) AcceptsInput() bool {
	return v.shown || v.mode == ScrollbarDefault
}
