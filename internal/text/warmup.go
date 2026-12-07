package text

// PrewarmGlyph attempts to cache a regular coverage glyph. It reports a
// miss when rasterization was attempted and stops on a full atlas without
// marking it for repacking. Subpixel and color glyphs are left to painting.
func (s *System) PrewarmGlyph(f *Font, id uint32, scale, x float32, shade Shade) (miss, room bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if f == nil || f.color || s.subpixel {
		return false, true
	}
	if s.full[0] {
		return false, false
	}
	q, n, _ := s.place(f, scale, false, x)
	key := glyphKey{font: f, id: id, scale: uint32(scale*256 + 0.5), subX: uint8(q), shade: f.shadeFor(shade)}
	if s.glyphs[key] != nil {
		return false, true
	}
	b := s.engine().glyph(f, id, scale, float32(q)/float32(n), key.shade, false)
	if b.color || b.subpixel {
		return true, true
	}
	var g GlyphImage
	if b.w > 0 && b.h > 0 && b.w <= 2048 && b.h <= 2048 {
		x, y, ok := s.MaskAtlas.Alloc(b.w, b.h)
		if !ok {
			return true, false
		}
		s.MaskAtlas.Put(x, y, b.w, b.h, b.pix, b.w)
		g = GlyphImage{OK: true, Thin: f.thin, X: uint16(x), Y: uint16(y), W: uint16(b.w), H: uint16(b.h),
			Left: float32(b.left), Top: float32(b.top)}
	}
	s.glyphs[key] = &atlasEntry{g, s.frame}
	return true, true
}
