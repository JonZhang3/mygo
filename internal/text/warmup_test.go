package text

import (
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

func TestPrewarmLeavesFullCoverageAtlasForPainting(t *testing.T) {
	s := New()
	s.subpixel = false
	g := s.Layout(Params{Text: "A", Style: Style{Size: 24}}).Lines[0].Glyphs[0]
	s.MaskAtlas = scene.NewAtlas(1, 2, 2)
	atlas := s.MaskAtlas
	generation, version := atlas.Generation(), atlas.Version()

	if miss, room := s.PrewarmGlyph(g.Font, g.ID, 1, 0, Flat); !miss || room {
		t.Fatal("prewarm did not report the atlas was out of space")
	}
	if s.MaskFull() || atlas.Generation() != generation || atlas.Version() != version {
		t.Fatal("prewarm changed the renderer's recovery state or texture")
	}
	s.MaskAtlas = scene.NewAtlas(1, 256, 256)
	if drawn := s.Glyph(g.Font, g.ID, 1, 0, Flat, false); !drawn.OK {
		t.Fatal("failed prewarm prevented the visible glyph from drawing")
	}
}
