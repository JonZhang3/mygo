package ui

import "time"

const (
	scrollbarFadeIn  = 80 * time.Millisecond
	scrollbarHold    = 650 * time.Millisecond
	scrollbarFadeOut = 220 * time.Millisecond
)

// ScrollbarVisibility tracks the desktop visibility policy for one viewport.
// Its zero value is ready for use. Update it during painting.
type ScrollbarVisibility struct {
	mode                 ScrollbarMode
	seen, shown, dragged bool
	x, y                 float64
	reveal, until        time.Time
	from                 float32
}

// Update returns the opacity at which to draw the scrollbar for the current
// offset. Hovered and keep apply to the default toolkit policy. A drag keeps
// the scrollbar visible in any mode.
func (v *ScrollbarVisibility) Update(p *Painter, x, y float64, hovered, dragging, keep bool) float32 {
	prefs := p.Preferences()
	if v.mode != prefs.ScrollbarMode {
		*v = ScrollbarVisibility{mode: prefs.ScrollbarMode}
	}
	var opacity float32
	switch v.mode {
	case ScrollbarAlways:
		opacity = 1
	case ScrollbarWhenScrolling:
		now := p.Now()
		if dragging || v.dragged {
			v.reveal, v.from = now, 1
			v.until = now.Add(scrollbarHold)
		} else if v.seen && (v.x != x || v.y != y) {
			if !now.Before(v.until) {
				// A new scroll during fade-out starts at the current opacity.
				v.reveal, v.from = now, v.opacityAt(now)
			}
			v.until = now.Add(scrollbarHold)
		}
		opacity = v.opacityAt(now)
		held := now.Before(v.until)
		switch {
		case dragging:
		case prefs.ReduceMotion:
			opacity = 0
			if held {
				opacity = 1
				p.After(v.until.Sub(now))
			} else {
				v.until = time.Time{}
			}
		case held && opacity == 1:
			p.After(v.until.Sub(now))
		case held || opacity > 0:
			p.AnimationFrameRate(60)
		}
	default:
		if hovered || dragging || keep {
			opacity = 1
		}
	}
	v.seen, v.shown, v.dragged, v.x, v.y = true, opacity > 0, dragging, x, y
	return opacity
}

func (v *ScrollbarVisibility) opacityAt(now time.Time) float32 {
	if v.until.IsZero() {
		return 0
	}
	if now.Before(v.until) {
		t := min(max(float32(now.Sub(v.reveal))/float32(scrollbarFadeIn), 0), 1)
		return v.from + (1-v.from)*EaseOut(t)
	}
	t := min(float32(now.Sub(v.until))/float32(scrollbarFadeOut), 1)
	return 1 - EaseInOut(t)
}

// AcceptsInput reports whether the scrollbar can take a pointer press.
// Under the default policy a press over the bar also works on pointer entry.
func (v *ScrollbarVisibility) AcceptsInput() bool {
	return v.shown || v.mode == ScrollbarDefault
}
