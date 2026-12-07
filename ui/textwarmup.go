package ui

import (
	"runtime"
	"time"

	"github.com/egoist/mygo/internal/text"
)

// TextWarmup tracks progress for one offscreen plain text paragraph. Its zero
// value is ready to use. A change to the template or string restarts it.
type TextWarmup struct {
	params      text.Params
	window      *Context
	generation  uint64
	scale, x    float32
	line, glyph int
	done        bool
}

// Done reports whether the paragraph was prepared or skipped.
func (w *TextWarmup) Done() bool { return w.done }

// PreparePlainText queues one cache-only operation for after this frame has
// presented. Call it while building a plain Text template with the style,
// width and horizontal position of the future text. At most one operation
// runs per frame. Requeue unfinished work on later frames as needed.
func (template Element) PreparePlainText(value string, warmup *TextWarmup) {
	e := template.node()
	if e == nil || e.kind != kindText || e.first != nil || warmup == nil || value == "" {
		return
	}
	rt := e.c.rt
	if rt.textWarmup != nil {
		return
	}
	rt.textWarmup = func(scale float32, deadline time.Time) {
		if e.tl == nil || e.tl.Params.Width <= 0 || e.tl.Params.Spans != "" {
			return
		}
		p := e.tl.Params
		p.Text = value
		x := e.x + e.contentX()
		if warmup.window != rt.public || warmup.generation != rt.gen || warmup.params != p || warmup.scale != scale || warmup.x != x {
			*warmup = TextWarmup{params: p, window: rt.public, generation: rt.gen, scale: scale, x: x}
		}
		if warmup.done {
			return
		}
		layout := rt.text.Layout(p)
		if runtime.GOOS != "darwin" || e.world.Set {
			warmup.done = true
			return
		}
		ts := e.resolvedText()
		shade := text.ShadeOf(ts.color.R, ts.color.G, ts.color.B)
		if e.c.theme.AntialiasedText {
			shade = text.Flat
		}
		for misses := 0; warmup.line < len(layout.Lines); {
			line := &layout.Lines[warmup.line]
			if warmup.glyph >= len(line.Glyphs) {
				warmup.glyph, warmup.line = 0, warmup.line+1
				continue
			}
			if misses >= 8 || !time.Now().Before(deadline) {
				return
			}
			g := line.Glyphs[warmup.glyph]
			warmup.glyph++
			if g.Object {
				continue
			}
			miss, room := rt.text.PrewarmGlyph(g.Font, g.ID, scale, (x+g.X)*scale, shade)
			if !room {
				break
			}
			if miss {
				misses++
			}
		}
		warmup.done = true
	}
}
