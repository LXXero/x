package vt

import (
	"fmt"
	"testing"
)

func TestASCIIAfterZeroSizeResize(t *testing.T) {
	for _, size := range [][2]int{{0, 2}, {10, 0}, {0, 0}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			fast, ref := NewEmulator(10, 2), newReferenceEmulator(10, 2)
			defer fast.Close()
			defer ref.Close()
			for _, e := range []*Emulator{fast, ref} {
				e.Resize(size[0], size[1])
				_, _ = e.WriteString("\x1b7")
				e.Resize(10, 2)
				_, _ = e.WriteString("\x1b8cde")
			}
			if diff := compareEmulators(fast, ref); diff != "" {
				t.Fatal(diff)
			}
		})
	}
}
