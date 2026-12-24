//go:build windows && (amd64 || arm64)

package windows

import "testing"

// The menus of titles the content draws follow the pointer and the keyboard
// as a menu bar's do, and leave the rest to the menu.
func TestMenuTitles(t *testing.T) {
	const top, submenu = 100, 200
	const popup = uintptr(mfPopup) << 16
	press := func(vk uintptr) msg { return msg{Message: wmKeyDown, WParam: vk} }
	for _, c := range []struct {
		name     string
		open     int
		item     uintptr // WM_MENUSELECT's flags of the item highlighted, in menu
		menu     uintptr
		m        msg
		taken    bool
		next     int
		keyboard bool
	}{
		{"another title", 0, 0, top, msg{Message: wmMouseMove, Pt: point{60, 5}}, true, 1, false},
		{"its own title", 0, 0, top, msg{Message: wmMouseMove, Pt: point{20, 5}}, false, -1, false},
		{"the menu", 0, 0, top, msg{Message: wmMouseMove, Pt: point{60, 50}}, false, -1, false},
		{"a pointer that rests", 0, 0, top, msg{Message: wmMouseMove, Pt: point{70, 5}}, false, -1, false},
		{"a press on its title", 0, 0, top, msg{Message: wmLButtonDown, Pt: point{20, 5}}, true, -1, false},
		{"a press on another", 0, 0, top, msg{Message: wmLButtonDown, Pt: point{60, 5}}, true, 1, false},
		{"a press outside", 0, 0, top, msg{Message: wmLButtonDown, Pt: point{300, 5}}, false, -1, false},
		{"Right", 0, 0, top, press(vkRight), true, 1, true},
		{"Right at the end", 1, 0, top, press(vkRight), true, 0, true},
		{"Left at the start", 0, 0, top, press(vkLeft), true, 1, true},
		{"Right into a submenu", 0, popup, top, press(vkRight), false, -1, false},
		{"Right in a submenu", 0, 0, submenu, press(vkRight), true, 1, true},
		{"Left out of a submenu", 0, 0, submenu, press(vkLeft), false, -1, false},
		{"Down", 0, 0, top, press(vkDown), false, -1, false},
	} {
		bar := &menuTitles{
			bounds:  []rect{{Left: 0, Top: 0, Right: 50, Bottom: 30}, {Left: 50, Top: 0, Right: 100, Bottom: 30}},
			menu:    top,
			open:    c.open,
			next:    -1,
			pointer: point{70, 5},
		}
		bar.selected(c.item, c.menu)
		taken := bar.filter(&c.m)
		if taken != c.taken || bar.next != c.next || bar.keyboard != c.keyboard || bar.leaving != c.taken {
			t.Errorf("%s: taken %v, next %d, keyboard %v; want %v, %d, %v", c.name, taken, bar.next, bar.keyboard, c.taken, c.next, c.keyboard)
		}
	}
}
