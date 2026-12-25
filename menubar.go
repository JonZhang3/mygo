package mygo

import (
	"runtime"

	"github.com/egoist/mygo/internal/platform"
)

// MenuBarTitle is a menu of a menu bar that the content of a window draws
// itself (Window.PopupMenuBar): Bounds is where its title is, relative to the
// top-left corner of the window's page area.
type MenuBarTitle struct {
	Item   *MenuItem // an item with a Submenu, already in a Menu
	Bounds Rectangle
}

// PopupMenuBar shows the submenu of titles[open] below its title, for a
// window whose content draws the titles of its menu bar, as in a hidden
// title bar. On Linux and Windows the menus then behave as those of a menu
// bar: pointing at another title, and Left and Right at the edge of a menu,
// show that title's menu instead, and a click on the title of the menu shown
// closes it. Elsewhere the one menu shows.
//
// shown is called on the main thread with the index of the menu that shows,
// each time another does, and with -1 once none does, for the content to
// highlight its title. It may be nil. PopupMenuBar returns once the menus are
// closed; do not call it while the window builds its view.
func (w *Window) PopupMenuBar(titles []MenuBarTitle, open int, shown func(open int)) {
	needsApp("Window.PopupMenuBar")
	if open < 0 || open >= len(titles) {
		return
	}
	if shown == nil {
		shown = func(int) {}
	}
	menu := func(i int) *platform.Menu {
		menuMu.Lock()
		defer menuMu.Unlock()
		if sub := titles[i].Item.sub; sub != nil {
			return sub.snapshotLocked()
		}
		return &platform.Menu{}
	}
	onMain(func() {
		if w.native == nil {
			return
		}
		if b, ok := backend().(platform.MenuBarBackend); ok {
			bounds := make([]platform.Rect, len(titles))
			for i, t := range titles {
				bounds[i] = platform.Rect(t.Bounds)
			}
			b.PopupMenuBar(w.native, bounds, open, menu, shown)
			return
		}
		shown(open)
		at := titles[open].Bounds
		backend().PopupMenu(menu(open), w.native, &platform.Point{X: at.X, Y: at.Y + at.Height})
		shown(-1)
	})
	runtime.KeepAlive(titles)
}
