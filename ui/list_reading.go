package ui

// ListReading preserves a reader's place through measured changes inside list
// rows. FollowTail permits advancing to newly arriving content while following
// the end. A collapsing row may leave space below the content until it grows.
type ListReading struct {
	FollowTail                bool
	manual, visible, neighbor readingPoint
	width, height             float32
	ready                     bool
	reserve                   float64
}

type readingPoint struct {
	followAnchor
	id         uint64
	owner      uint64
	ownerTop   float64
	elementTop float64
}

type readingElement struct {
	row  int
	node *node
}

// Mark registers a stable element inside a row as a reading anchor for this
// layout. Pass hold when the reader operates the element to keep its top at
// its presented position through subsequent layouts until navigation.
func (r *ListReading) Mark(element Element, hold bool) {
	n := element.node()
	if n == nil {
		return
	}
	for row := n; row.parent != nil; row = row.parent {
		p := row.parent
		if !row.listRow || p.list == nil || p.list.s.Reading != r {
			continue
		}
		f := p.list
		i := row.rowIndex
		f.readingElements = append(f.readingElements, readingElement{i, n})
		if hold && n.st.h > 0 {
			r.manual = readingPoint{followAnchor: followAnchor{row: i, key: f.s.rowKey(i), top: float64(row.st.y - p.st.y)}, id: n.id, elementTop: float64(n.st.y - p.st.y)}
			// Retain a preceding marked title as fallback when the clicked
			// child disappears while the owning row remains.
			for j := len(f.readingElements) - 2; j >= 0; j-- {
				m := f.readingElements[j]
				if m.row == i && m.node.id != n.id && m.node.st.h > 0 && m.node.st.y <= n.st.y {
					r.manual.owner, r.manual.ownerTop = m.node.id, float64(m.node.st.y-p.st.y)
					break
				}
			}
			f.s.req = listRequest{}
			f.s.followPaused, f.s.following = true, false
		}
		return
	}
}

// EndSpace reports the temporary scroll range below the real content.
func (r *ListReading) EndSpace() float64 { return r.reserve }

// Navigate drops the selected control while retaining the range the reader
// can scroll through after a collapse.
func (r *ListReading) Navigate() { r.manual = readingPoint{} }

// Release yields a held anchor to navigation or a new transcript.
func (r *ListReading) Release() {
	*r = ListReading{FollowTail: r.FollowTail}
}

// rowTop measures the selected descendant at the new width before the list
// clamps its scroll offset. Element references belong only to this listFrame.
func (f *listFrame) readingTop(p readingPoint, i int, cw, height float32) float64 {
	if p.id != 0 {
		row := f.rows[f.at[i]].e
		layoutBox(row, cw, height)
		target := row.find(p.id)
		if (target == nil || target.h <= 0) && p.owner != 0 {
			target = row.find(p.owner)
			p.elementTop = p.ownerTop
		}
		if target != nil && target.h > 0 {
			_, y := laidOutOrigin(target)
			_, top := laidOutOrigin(row)
			return p.elementTop - float64(y-top)
		}
	}
	return p.top
}

func (f *listFrame) rememberReading(row, neighbor listRow, height float64) {
	first, top := row.i, row.y
	r := f.s.Reading
	r.neighbor = readingPoint{followAnchor: followAnchor{row: neighbor.i, key: neighbor.key, top: neighbor.y}}
	r.visible = readingPoint{followAnchor: followAnchor{row: first, key: row.key, top: top}}
	_, rowY := laidOutOrigin(row.e)
	best := height
	for _, m := range f.readingElements {
		if m.row != first || m.node.h <= 0 {
			continue
		}
		_, y := laidOutOrigin(m.node)
		offset := top + float64(y-rowY)
		if offset+float64(m.node.h) <= 0 || offset >= best {
			continue
		}
		best = offset
		r.visible.id, r.visible.elementTop = m.node.id, offset
	}
}

// placeReading selects the layout anchor and creates only as much end space as
// that anchor requires. Navigation requests always take precedence.
func (f *listFrame) placeReading(a int, ya, padBottom float64, cw, h float32, ensure func(int) bool) (int, float64, float64, bool) {
	s, n := f.s, f.n
	reading, hs, gap, H := s.Reading, &s.heights, s.gap, float64(h)
	ht := hs.height
	holding := false
	following := s.follows()
	if s.req.set {
		reading.Release()
	} else if s.moveScroll != 0 || s.moveJump {
		reading.Navigate()
	}
	stable := reading.ready && reading.width == cw && reading.height == h
	basePadding := padBottom
	if stable && s.moveScroll != 0 {
		padBottom += reading.reserve
	}
	if stable && !s.req.set && s.moveScroll == 0 && !s.moveJump {
		p := reading.visible
		if reading.manual.id != 0 {
			p = reading.manual
		}
		i, ok := p.resolve(s, n)
		if !ok && reading.manual.id != 0 {
			reading.Navigate()
			p = reading.visible
			i, ok = p.resolve(s, n)
		}
		if !ok && reading.neighbor.key != nil {
			p = reading.neighbor
			i, ok = p.resolve(s, n)
		}
		if ok && ensure(i) {
			if following && reading.FollowTail {
				// Following shows the real end. Space kept for the reader's
				// place would push rows that shrank out of view above it.
				ya = H - padBottom - ht(a)
			} else {
				want := f.readingTop(p, i, cw, float32(ht(i)))
				// Include bottom padding in physical scroll extent only.
				if _, measuredEnd := f.at[n-1]; measuredEnd && s.padTop+hs.top(i, gap)-want > .01 {
					padBottom = max(padBottom, H-want-(hs.top(n, gap)-hs.top(i, gap)-gap))
				}
				a, ya = i, want
				holding = true
			}
		}
	}
	reading.reserve = padBottom - basePadding
	reading.ready, reading.width, reading.height = true, cw, h
	return a, ya, padBottom, holding
}
