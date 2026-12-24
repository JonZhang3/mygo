//go:build windows

package e2e

import (
	"slices"
	"testing"

	"github.com/egoist/mygo"
	win "github.com/egoist/mygo/internal/windows"
	"github.com/egoist/mygo/ui"
)

// A window that draws the titles of its menu bar shows their menus as a menu
// bar does: Right goes on to the next title's menu, whose first item the
// keyboard then has.
func TestPopupMenuBar(t *testing.T) {
	chosen := make(chan string, 1)
	item := func(label string) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { chosen <- label }}
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "File", Submenu: []*mygo.MenuItem{item("New")}},
		{Label: "Edit", Submenu: []*mygo.MenuItem{item("Undo"), item("Redo")}},
	})
	w := newWindow(t, mygo.WindowOptions{Title: "Drawn menu bar", Width: 400, Height: 300, Content: ui.View(func(c *ui.Context) { ui.Box(c).Fill() })})
	takeForeground(w)
	front := false
	mygo.RunOnMain(func() { front = win.TestForeground(w.NativeHandle()) })
	if !front {
		t.Skip("the window cannot come to the front, where the keyboard types")
	}
	var titles []mygo.MenuBarTitle
	for i, it := range menu.Items() {
		titles = append(titles, mygo.MenuBarTitle{Item: it, Bounds: mygo.Rectangle{X: 50 * i, Width: 50, Height: 30}})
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
	eventually(t, "the first menu", showing("New"))
	mygo.RunOnMain(func() { win.TestPressKeys(0x27) }) // VK_RIGHT
	eventually(t, "the next menu", showing("Undo", "Redo"))
	mygo.RunOnMain(func() { win.TestPressKeys(0x28, 0x0D) }) // VK_DOWN, VK_RETURN
	if got := <-chosen; got != "Redo" {
		t.Errorf("chose %q, want Redo", got)
	}
	<-closed
	if want := []int{0, 1, -1}; !slices.Equal(shown, want) {
		t.Errorf("shown was told %v, want %v", shown, want)
	}
}
