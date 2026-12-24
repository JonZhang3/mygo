//go:build windows && (amd64 || arm64)

package windows

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// TestMenuText keeps the mnemonic of the label, shows the subtitle's and
// badge's ampersands as they are, and puts the badge in the column of the
// shortcuts, which a menu bar doesn't have.
func TestMenuText(t *testing.T) {
	for _, tt := range []struct {
		subtitle, badge, accel string
		bar                    bool
		want                   string
	}{
		{"", "", "", false, "&Open"},
		{"Bed & Bath", "", "", false, "&Open — Bed && Bath"},
		{"", "", "Ctrl+O", false, "&Open\tCtrl+O"},
		{"", "12 & 3 ms", "", false, "&Open\t12 && 3 ms"},
		{"Bed & Bath", "12 & 3 ms", "Ctrl+O", false, "&Open — Bed && Bath\t12 && 3 ms  Ctrl+O"},
		{"", "12 & 3 ms", "", true, "&Open  12 && 3 ms"},
	} {
		it := &platform.MenuItem{Label: "&Open", Subtitle: tt.subtitle, Badge: tt.badge}
		if got := menuText(it, tt.accel, tt.bar); got != tt.want {
			t.Errorf("menuText(%q, %q, %q, %v) = %q, want %q", tt.subtitle, tt.badge, tt.accel, tt.bar, got, tt.want)
		}
	}
}
