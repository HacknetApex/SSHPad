package update

import "testing"

func TestIsNewer(t *testing.T) {
	cases := []struct {
		remote string
		local  string
		want   bool
	}{
		{"26.12.7", "26.12.6", true},
		{"26.12.6", "26.12.6", false},
		{"26.12.5", "26.12.6", false},
		{"26.12.10", "26.12.9", true},
		{"26.13.0", "26.12.31", true},
		{"27.1.1", "26.12.31", true},
	}
	for _, c := range cases {
		if got := IsNewer(c.remote, c.local); got != c.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", c.remote, c.local, got, c.want)
		}
	}
}
