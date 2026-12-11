// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"strconv"
	"strings"
)

// CompareVersion compares two semantic version strings.
// Returns:
//
//	-1 if v1 < v2
//	 0 if v1 == v2
//	 1 if v1 > v2
//
// Supports formats like "v1.2.3", "1.2.3", "1.2", "1". Non-numeric parts are treated as 0.
func CompareVersion(v1, v2 string) int {
	parts1 := strings.Split(strings.TrimPrefix(strings.TrimSpace(v1), "v"), ".")
	parts2 := strings.Split(strings.TrimPrefix(strings.TrimSpace(v2), "v"), ".")

	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		var n1, n2 int
		if i < len(parts1) {
			if parsed, err := strconv.Atoi(parts1[i]); err == nil {
				n1 = parsed
			}
		}
		if i < len(parts2) {
			if parsed, err := strconv.Atoi(parts2[i]); err == nil {
				n2 = parsed
			}
		}

		if n1 < n2 {
			return -1
		}
		if n1 > n2 {
			return 1
		}
	}

	return 0
}

// trimReleaseVersion 去掉 GitHub Release 标签开头的一个 v，便于和数字版本比较。
func trimReleaseVersion(version string) string {
	if len(version) > 1 && (version[0] == 'v' || version[0] == 'V') {
		return version[1:]
	}
	return version
}

// IsVersionNewer returns true if latest is newer than current,
// i.e., current < latest in semantic version ordering.
func IsVersionNewer(current, latest string) bool {
	return CompareVersion(trimReleaseVersion(current), trimReleaseVersion(latest)) < 0
}
