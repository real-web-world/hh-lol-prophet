package bdk

import "testing"

func TestCompareVersion(t *testing.T) {
	cases := []struct {
		v1, v2 string
		want   int
	}{
		{"0.3.0", "0.3.0", 0},
		{"v0.3.1", "0.3.0", 1},
		{"0.2.9", "0.3.0", -1},
		{"0.3.0-beta.1", "0.3.0", 0},
		{"1.0.0", "0.99.99", 1},
		{"1.2", "1.2.0", 0},
	}
	for _, tc := range cases {
		if got := CompareVersion(tc.v1, tc.v2); got != tc.want {
			t.Errorf("CompareVersion(%q, %q) = %d，期望 %d", tc.v1, tc.v2, got, tc.want)
		}
	}
}
