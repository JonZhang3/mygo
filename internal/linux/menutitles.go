//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"github.com/ebitengine/purego"

	"github.com/egoist/mygo/internal/platform"
)

// The menus of a menu bar whose titles the content draws (PopupMenuBar) are
// context menus, which grab the pointer and the keyboard: GTK gives a menu the
// events of the app's other widgets while it shows. The menus hear those
// before GTK's own handlers do, and close for another title's menu, as the
// menus of a GtkMenuBar do by themselves.

// menuTitles is the menu bar whose menus show.
type menuTitles struct {
	w      *window
	bounds []platform.Rect // the titles, in the content's coordinates
	menu   ptr             // the menu shown, without its submenus
	open   int
	// next is the title whose menu shows once this one closed, or -1.
	next int
	// keyboard tells that a key chose the menu, whose first item it
	// highlights.
	keyboard bool
}

var (
	cbTitlesPointer, cbTitlesKey ptr

	gtkMenuShellGetSelectedItem func(shell ptr) ptr
	gtkMenuShellSelectFirst     func(shell ptr, searchSensitive bool)
)

func initMenuTitles() {
	if cbTitlesPointer != 0 {
		return
	}
	mustBind(libGTK, &gtkMenuShellGetSelectedItem, "gtk_menu_shell_get_selected_item")
	mustBind(libGTK, &gtkMenuShellSelectFirst, "gtk_menu_shell_select_first")
	// The pointer moved to another title, or a finger pressed one.
	cbTitlesPointer = purego.NewCallback(func(menu, event, _ ptr) bool {
		t := theBackend.menuTitles
		if t == nil || t.next >= 0 {
			return false
		}
		if i := t.titleAt(menu, event); i >= 0 && i != t.open {
			t.leave(i, false)
			return true
		}
		return false
	})
	cbTitlesKey = purego.NewCallback(func(menu, event, _ ptr) bool {
		t := theBackend.menuTitles
		// GdkEventKey: state 24, keyval 28.
		if t == nil || t.next >= 0 || len(t.bounds) < 2 || field[uint32](event, 24)&modifierMask != 0 {
			return false
		}
		item := gtkMenuShellGetSelectedItem(menu)
		var sub ptr
		if item != 0 {
			sub = gtkMenuItemGetSubmenu(item)
		}
		switch field[uint32](event, 28) {
		case 0xff51, 0xff96: // Left, KP_Left
			// In a submenu, and with one open, Left closes it.
			if menu != t.menu || sub != 0 && gtkWidgetGetVisible(sub) {
				return false
			}
			t.leave(t.step(-1), true)
			return true
		case 0xff53, 0xff98: // Right, KP_Right
			if sub != 0 {
				return false // opens it
			}
			t.leave(t.step(1), true)
			return true
		}
		return false
	})
}

// titleAt returns the title under the pointer of a motion or a button event
// that menu heard, or -1.
func (t *menuTitles) titleAt(menu, event ptr) int {
	// GdkEventMotion and GdkEventButton: x_root 64, y_root 72. The event's
	// own window and position are the grab's, not always the content's.
	x, y := int(field[float64](event, 64)), int(field[float64](event, 72))
	if inWidget(menu, x, y) || inWidget(t.menu, x, y) {
		return -1 // a menu covers the titles where it has no room below them
	}
	content := t.w.contentWindow()
	if content == 0 {
		return -1
	}
	var left, top int32
	gdkWindowGetOrigin(content, &left, &top)
	x, y = x-int(left), y-int(top)
	for i, r := range t.bounds {
		if x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height {
			return i
		}
	}
	return -1
}

// inWidget reports whether a point of the screen is on a widget's window.
func inWidget(widget ptr, x, y int) bool {
	win := gtkWidgetGetWindow(widget)
	if win == 0 {
		return false
	}
	var left, top, width, height int32
	gdkWindowGetOrigin(win, &left, &top)
	gdkWindowGetGeometry(win, nil, nil, &width, &height)
	return x >= int(left) && x < int(left+width) && y >= int(top) && y < int(top+height)
}

// step returns the title by after the one open, around the ends.
func (t *menuTitles) step(by int) int {
	return (t.open + by + len(t.bounds)) % len(t.bounds)
}

// leave closes the menu for that of title next.
func (t *menuTitles) leave(next int, keyboard bool) {
	t.next, t.keyboard = next, keyboard
	gtkMenuShellDeactivate(t.menu)
}

// follow makes a menu and its submenus, which grab the events while they
// show, watch for the titles.
func (t *menuTitles) follow(menu ptr) {
	connect(menu, "motion-notify-event", cbTitlesPointer, 0)
	connect(menu, "button-press-event", cbTitlesPointer, 0)
	connect(menu, "key-press-event", cbTitlesKey, 0)
	items := gtkContainerGetChildren(menu)
	for node := items; node != 0; node = field[ptr](node, 8) {
		if sub := gtkMenuItemGetSubmenu(field[ptr](node, 0)); sub != 0 {
			t.follow(sub)
		}
	}
	gListFree(items)
}

// PopupMenuBar shows the menus of a menu bar whose titles the content draws
// (platform.MenuBarBackend).
func (b *Backend) PopupMenuBar(pw platform.Window, titles []platform.Rect, open int, menu func(int) *platform.Menu, shown func(int)) {
	w, _ := pw.(*window)
	if w == nil || w.closed || b.menuTitles != nil {
		return
	}
	initMenuTitles()
	t := &menuTitles{w: w, bounds: titles, next: open}
	b.menuTitles = t
	defer func() { b.menuTitles = nil }()
	for t.next >= 0 && !w.closed {
		t.open, t.next = t.next, -1
		shown(t.open)
		m, at := menu(t.open), titles[t.open]
		pos := platform.Point{X: at.X, Y: at.Y + at.Height}
		if m.RightToLeft {
			pos.X += at.Width // the menu's end
		}
		b.popupMenu(m, w, &pos, func(native ptr) {
			t.menu = native
			t.follow(native)
			if t.keyboard {
				gtkMenuShellSelectFirst(native, true)
			}
		})
	}
	if !w.closed && w.surface != nil {
		// The menus had the pointer, which the content still takes to be over
		// the first title.
		w.surface.send(platform.SurfaceEvent{Kind: platform.PointerLeave})
	}
	shown(-1)
}
