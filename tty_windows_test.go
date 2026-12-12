//go:build windows
// +build windows

package tty

import (
	"fmt"
	"testing"
)

func TestFunctionKeySequence(t *testing.T) {
	keys := []struct{ plain, modified string }{
		{"\x1bOP", "\x1b[1;%dP"},
		{"\x1bOQ", "\x1b[1;%dQ"},
		{"\x1bOR", "\x1b[1;%dR"},
		{"\x1bOS", "\x1b[1;%dS"},
		{"\x1b[15~", "\x1b[15;%d~"},
		{"\x1b[17~", "\x1b[17;%d~"},
		{"\x1b[18~", "\x1b[18;%d~"},
		{"\x1b[19~", "\x1b[19;%d~"},
		{"\x1b[20~", "\x1b[20;%d~"},
		{"\x1b[21~", "\x1b[21;%d~"},
		{"\x1b[23~", "\x1b[23;%d~"},
		{"\x1b[24~", "\x1b[24;%d~"},
	}
	for _, tc := range []struct {
		state    dword
		modifier int
	}{
		{0, 1},
		{shiftPressed, 2},
		{leftAltPressed, 3},
		{shiftPressed | rightAltPressed, 4},
		{rightCtrlPressed, 5},
		{shiftPressed | leftCtrlPressed, 6},
		{leftCtrlPressed | rightAltPressed, 7},
		{shiftPressed | rightCtrlPressed | leftAltPressed, 8},
		{0xe0, 1}, // Num Lock, Scroll Lock and Caps Lock
		{shiftPressed | ctrlPressed | altPressed | 0xe0, 8},
	} {
		for i, key := range keys {
			want := key.plain
			if tc.modifier != 1 {
				want = fmt.Sprintf(key.modified, tc.modifier)
			}
			got := functionKeySequence(word(0x70+i), tc.state)
			if string(got) != want {
				t.Errorf("F%d with state %#x = %q, want %q", i+1, tc.state, string(got), want)
			}
		}
	}
}

func TestFunctionKeySequenceIgnoresOtherKeys(t *testing.T) {
	for _, vk := range []word{0x25, 0x6f, 0x7c, 0x87} { // Left, Divide, F13, F24
		if got := functionKeySequence(vk, leftCtrlPressed); got != nil {
			t.Errorf("virtual key %#x = %q, want nil", vk, string(got))
		}
	}
}
