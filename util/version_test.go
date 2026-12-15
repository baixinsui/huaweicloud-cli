// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import "testing"

func TestCompareVersion(t *testing.T) {
	tests := []struct {
		name     string
		v1       string
		v2       string
		expected int
	}{
		// Equal versions
		{name: "identical versions", v1: "1.2.3", v2: "1.2.3", expected: 0},
		{name: "identical two-segment", v1: "1.2", v2: "1.2", expected: 0},
		{name: "identical single-segment", v1: "1", v2: "1", expected: 0},

		// v1 < v2
		{name: "minor less", v1: "1.1.0", v2: "1.2.0", expected: -1},
		{name: "patch less", v1: "1.2.3", v2: "1.2.4", expected: -1},
		{name: "major less", v1: "0.9.9", v2: "1.0.0", expected: -1},
		{name: "fewer segments treated as 0", v1: "1.2", v2: "1.2.1", expected: -1},
		{name: "single vs multi segment", v1: "1", v2: "1.0.1", expected: -1},

		// v1 > v2
		{name: "minor greater", v1: "1.3.0", v2: "1.2.0", expected: 1},
		{name: "patch greater", v1: "1.2.5", v2: "1.2.4", expected: 1},
		{name: "major greater", v1: "2.0.0", v2: "1.9.9", expected: 1},
		{name: "more segments greater", v1: "1.2.1", v2: "1.2", expected: 1},

		// Critical: dictionary-order trap (the bug this fixes)
		{name: "9 vs 10 dictionary trap", v1: "1.9.0", v2: "1.10.0", expected: -1},
		{name: "99 vs 100 dictionary trap", v1: "1.99.0", v2: "1.100.0", expected: -1},
		{name: "single digit vs double digit", v1: "7.3.9", v2: "7.3.12", expected: -1},

		// Non-numeric parts treated as 0
		{name: "non-numeric v1 part", v1: "1.beta.3", v2: "1.0.3", expected: 0},
		{name: "non-numeric v2 part", v1: "1.0.3", v2: "1.beta.3", expected: 0},
		{name: "both non-numeric", v1: "1.alpha.3", v2: "1.beta.3", expected: 0},

		// Edge cases
		{name: "empty strings equal", v1: "", v2: "", expected: 0},
		{name: "empty vs zero", v1: "", v2: "0", expected: 0},
		{name: "leading zeros", v1: "1.02.3", v2: "1.2.3", expected: 0},
		{name: "trailing zeros equal", v1: "1.0.0", v2: "1", expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CompareVersion(tt.v1, tt.v2)
			if result != tt.expected {
				t.Errorf("CompareVersion(%q, %q) = %d, want %d", tt.v1, tt.v2, result, tt.expected)
			}
		})
	}
}

func TestIsVersionNewer(t *testing.T) {
	tests := []struct {
		name     string
		current  string
		latest   string
		expected bool
	}{
		{name: "current is older", current: "1.2.3", latest: "1.2.4", expected: true},
		{name: "current is same", current: "1.2.3", latest: "1.2.3", expected: false},
		{name: "current is newer", current: "1.2.4", latest: "1.2.3", expected: false},
		{name: "dictionary trap - 9 vs 10", current: "1.9.0", latest: "1.10.0", expected: true},
		{name: "dictionary trap - 9 vs 10 reversed", current: "1.10.0", latest: "1.9.0", expected: false},
		{name: "real world example", current: "7.3.9", latest: "7.3.12", expected: true},
		{name: "release tag prefix is newer than dev version", current: "0.1", latest: "v1.0.0", expected: true},
		{name: "release tag matches numeric version", current: "v1.0.0", latest: "1.0.0", expected: false},
		{name: "numeric version matches release tag", current: "1.0.0", latest: "v1.0.0", expected: false},
		{name: "same release tag", current: "v1.0.0", latest: "v1.0.0", expected: false},
		{name: "newer release tag", current: "v1.2.3", latest: "v1.2.4", expected: true},
		{name: "release tag dictionary trap", current: "v1.10.0", latest: "v1.9.0", expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsVersionNewer(tt.current, tt.latest)
			if result != tt.expected {
				t.Errorf("IsVersionNewer(%q, %q) = %v, want %v", tt.current, tt.latest, result, tt.expected)
			}
		})
	}
}
