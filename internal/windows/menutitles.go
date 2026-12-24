//go:build windows && (amd64 || arm64)

package windows

import (
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

// The menus of a menu bar whose titles the content draws (PopupMenuBar) are
// popups, whose loop takes the mouse and the keyboard: a message filter hook
// sees what the loop reads, and leaves the popup for another title's, as a
// menu bar of Windows' does by itself.

const (
	whMsgFilter    = ^uintptr(0) // -1
	msgfMenu       = 2
	wmMenuSelect   = 0x011F
	tpmNoAnimation = 0x4000
	vkLeft         = 0x25
	vkRight        = 0x27
	vkDown         = 0x28
)

// menuTitles is the menu bar whose menus show.
type menuTitles struct {
	bounds []rect // the titles, in screen pixels
	menu   uintptr
	open   int
	// next is the title whose menu shows once the popup closed, or -1, and
	// leaving tells that it is closing for it, or for good.
	next    int
	leaving bool
	// keyboard tells that a key chose the menu, whose first item it
	// highlights.
	keyboard bool
	// pointer is where the mouse was last: Windows also sends moves when
	// only the windows under it changed.
	pointer point
	// nested tells that the item highlighted is in a submenu, and opens that
	// it has one.
	nested, opens bool
}

// titleAt returns the title at a screen position, or -1.
func (t *menuTitles) titleAt(p point) int {
	for i, r := range t.bounds {
		if p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom {
			return i
		}
	}
	return -1
}

// step returns the title by after the one open, around the ends.
func (t *menuTitles) step(by int) int {
	return (t.open + by + len(t.bounds)) % len(t.bounds)
}

// leave closes the popup, for the menu of title next, or for good with -1.
func (t *menuTitles) leave(next int, keyboard bool) {
	t.next, t.keyboard, t.leaving = next, keyboard, true
	procEndMenu.Call()
}

// selected notes the item highlighted (WM_MENUSELECT).
func (t *menuTitles) selected(wp, menu uintptr) {
	closed := hiword(wp) == 0xFFFF && menu == 0
	t.nested = !closed && menu != t.menu
	t.opens = !closed && uintptr(hiword(wp))&mfPopup != 0
}

// filter handles a message the menu loop read, and reports whether the loop
// must not see it.
func (t *menuTitles) filter(m *msg) bool {
	if t.leaving {
		return false
	}
	switch m.Message {
	case wmMouseMove, wmNCMouseMove:
		if m.Pt == t.pointer {
			return false
		}
		t.pointer = m.Pt
		if i := t.titleAt(m.Pt); i >= 0 && i != t.open {
			t.leave(i, false)
			return true
		}
	case wmLButtonDown, wmLButtonDblClk, wmNCLButtonDown, wmNCLButtonDblClk:
		// The content must not see the press, which would open the menu
		// again.
		if i := t.titleAt(m.Pt); i == t.open {
			t.leave(-1, false)
			return true
		} else if i >= 0 {
			t.leave(i, false)
			return true
		}
	case wmKeyDown:
		switch {
		case len(t.bounds) < 2:
		case m.WParam == vkLeft && !t.nested:
			t.leave(t.step(-1), true)
			return true
		case m.WParam == vkRight && !t.opens:
			t.leave(t.step(1), true)
			return true
		}
	}
	return false
}

func menuFilter(code, wp, lp uintptr) uintptr {
	if t := theBackend.menuTitles; t != nil && int32(code) == msgfMenu && t.filter((*msg)(native(lp))) {
		return 1
	}
	r, _, _ := procCallNextHookEx.Call(0, code, wp, lp)
	return r
}

// PopupMenuBar shows the menus of a menu bar whose titles the content draws.
func (b *Backend) PopupMenuBar(pw platform.Window, titles []platform.Rect, open int, menu func(int) *platform.Menu, shown func(int)) {
	w, _ := pw.(*window)
	if w == nil || w.closed || b.menuTitles != nil {
		return
	}
	dpi := dpiOf(w.hwnd)
	var origin point
	procClientToScreen.Call(w.hwnd, uintptr(unsafe.Pointer(&origin)))
	t := &menuTitles{next: open}
	for _, r := range titles {
		t.bounds = append(t.bounds, rect{
			Left: origin.X + toPx(r.X, dpi), Top: origin.Y + toPx(r.Y, dpi),
			Right: origin.X + toPx(r.X+r.Width, dpi), Bottom: origin.Y + toPx(r.Y+r.Height, dpi),
		})
	}
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&t.pointer)))
	b.menuTitles = t
	defer func() { b.menuTitles = nil }()
	hook, _, _ := procSetWindowsHookExW.Call(whMsgFilter, menuFilterCallback(), 0, uintptr(currentThreadID()))
	if hook != 0 {
		defer procUnhookWindowsHookEx.Call(hook)
	}
	var flags uintptr = tpmVertical
	for t.next >= 0 && !w.closed {
		t.open, t.next, t.leaving, t.nested, t.opens = t.next, -1, false, false, false
		shown(t.open)
		if b.popupTitle(w, t, menu(t.open), flags, shown) {
			return
		}
		// One menu replaces another at once, as in a menu bar.
		flags |= tpmNoAnimation
	}
	shown(-1)
}

// popupTitle shows the menu of the title open, and reports whether an item
// was chosen, which it runs once no menu shows.
func (b *Backend) popupTitle(w *window, t *menuTitles, m *platform.Menu, flags uintptr, shown func(int)) bool {
	owner := b.menus.newOwner()
	defer b.menus.drop(owner)
	title := t.bounds[t.open]
	t.menu = b.buildMenu(m, false, owner, nil, dpiOf(w.hwnd))
	defer procDestroyMenu.Call(t.menu)
	if t.keyboard {
		postMessage(w.hwnd, wmKeyDown, vkDown, 0)
	}
	cmd := b.trackPopup(t.menu, w.hwnd, point{X: title.Left, Y: title.Bottom}, flags, &title)
	if cmd == 0 {
		return false
	}
	shown(-1)
	if !w.closed {
		b.menuCommand(cmd, w)
	}
	return true
}
