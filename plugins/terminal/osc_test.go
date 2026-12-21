package terminal

import (
	"slices"
	"testing"
)

// A program's status report reaches the app however its output is split
// into reads, and only whole commands of the numbers the app asked for.
func TestOSCScannerReportsListedCommands(t *testing.T) {
	output := "a\x1b]7501;state=idle\x1b\\b\x1b]0;title\x07\x1b]7501;state=working\x07" +
		"\x1b]7501;cut\x1b[0m\x1b]7501;canceled\x18\x1b]75011;other\x07\x1b]7501;state=done\x1b\\"
	want := []string{"state=idle", "state=working", "state=done"}
	for size := 1; size <= len(output); size++ {
		s := oscScanner{numbers: []int{7501}}
		var got []string
		for i := 0; i < len(output); i += size {
			s.feed([]byte(output[i:min(i+size, len(output))]), func(number int, text string) {
				if number != 7501 {
					t.Fatalf("reported %d", number)
				}
				got = append(got, text)
			})
		}
		if !slices.Equal(got, want) {
			t.Fatalf("reads of %d bytes: got %q, want %q", size, got, want)
		}
	}
	s := oscScanner{numbers: []int{7501}}
	long := make([]byte, oscLimit+1)
	for i := range long {
		long[i] = 'x'
	}
	called := false
	s.feed(append(append([]byte("\x1b]7501;"), long...), '\x07'), func(int, string) { called = true })
	if called {
		t.Fatal("an oversized command reached the app")
	}
}
