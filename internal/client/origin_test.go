package client

import "testing"

func TestApprovalOrigin(t *testing.T) {
	for _, tc := range []struct {
		base, approval string
		accepted       bool
	}{
		{"https://example.test", "https://EXAMPLE.test:443/device", true},
		{"http://[::1]:8000", "http://[::1]:8000/device", true},
		{"https://example.test", "https://user@example.test/device", false},
		{"https://example.test", "https://another.test/device", false},
		{"https://example.test", "http://example.test:443/device", false},
	} {
		if New(tc.base, "", nil).IsAPIOrigin(tc.approval) != tc.accepted {
			t.Errorf("unexpected approval decision for %s and %s", tc.base, tc.approval)
		}
	}
}
