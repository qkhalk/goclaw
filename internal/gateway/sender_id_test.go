package gateway

import (
	"strings"
	"testing"
)

func TestIsValidSenderID(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"1490551986", true},
		{"group:-100123456", true},
		{"browser:abc.def", true},
		{strings.Repeat("a", 128), true},
		{"has space", false},
		{"", false},
		{strings.Repeat("a", 129), false},
		{"tab\tid", false},
		{"newline\nid", false},
	}
	for _, tc := range cases {
		if got := IsValidSenderID(tc.in); got != tc.want {
			t.Errorf("IsValidSenderID(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
