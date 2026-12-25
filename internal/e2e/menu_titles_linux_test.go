//go:build linux && !android && (amd64 || arm64)

package e2e

import (
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/linux"
	"github.com/egoist/mygo/ui"
)

// A window that draws the titles of its menu bar shows their menus as a menu
// bar does: Left and Right, but for the keys of a submenu, and the pointer go
// on to another title's menu, whose first item a key then has.
func TestPopupMenuBarLinux(t *testing.T) {
	chosen := make(chan string, 1)
	item := func(label string) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { chosen <- label }}
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "File", Submenu: []*mygo.MenuItem{{Label: "Recent", Submenu: []*mygo.MenuItem{item("Notes")}}, item("New")}},
		{Label: "Edit", Submenu: []*mygo.MenuItem{item("Undo"), item("Redo")}},
	})
	w := newWindow(t, mygo.WindowOptions{X: 40, Y: 40, Width: 400, Height: 300, TitleBarStyle: mygo.TitleBarHidden,
		Content: ui.View(func(c *ui.Context) { ui.Box(c).Fill() })})
	eventually(t, "the window to show", w.IsVisible)
	press := func(key string) (ok bool) {
		mygo.RunOnMain(func() { ok = linux.TestPressKeys(key) })
		return ok
	}
	point := func(x, y int) (ok bool) {
		at := w.Bounds()
		mygo.RunOnMain(func() { ok = linux.TestMovePointer(at.X+x, at.Y+y) })
		return ok
	}
	if !point(200, 250) {
		t.Skip("no X server")
	}
	var titles []mygo.MenuBarTitle
	for i, it := range menu.Items() {
		titles = append(titles, mygo.MenuBarTitle{Item: it, Bounds: mygo.Rectangle{X: 200 * i, Width: 200, Height: 30}})
	}
	var shown []int
	closed := make(chan struct{})
	go func() {
		w.PopupMenuBar(titles, 0, func(open int) { shown = append(shown, open) })
		close(closed)
	}()
	showing := func(want ...string) func() bool {
		return func() bool { menus, _ := popupMenus(); return len(menus) == 1 && slices.Equal(menus[0], want) }
	}
	file, edit := showing("Recent", "New"), showing("Undo", "Redo")
	eventually(t, "the first menu", file)
	press("Right")
	eventually(t, "Right to show the next menu", edit)
	press("Left")
	eventually(t, "Left to show the menu before", file)
	press("Right") // opens the submenu of the first item
	press("Right") // has no submenu to open
	eventually(t, "Right in a submenu to show the next menu", edit)
	point(100, 15)
	eventually(t, "the menu of the title under the pointer", file)
	point(300, 15)
	eventually(t, "the menu of the other title under the pointer", edit)
	press("Down")
	press("Down")
	press("Return")
	if got := <-chosen; got != "Redo" {
		t.Errorf("chose %q, want Redo", got)
	}
	<-closed
	if want := []int{0, 1, 0, 1, 0, 1, -1}; !slices.Equal(shown, want) {
		t.Errorf("shown was told %v, want %v", shown, want)
	}
}
