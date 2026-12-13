package client

import "testing"

func TestBypassProxyForSRVName(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://proxy.example:3128")
	t.Setenv("NO_PROXY", "dut1.example,dut2.example:7778")

	for _, tt := range []struct {
		name    string
		address string
		want    bool
	}{
		{"dut1.example", "controller.example:7777", true},
		{"dut2.example", "controller.example:7778", true},
		{"dut2.example", "controller.example:7777", false},
		{"dut3.example", "controller.example:7777", false},
		{"", "controller.example:7777", false},
	} {
		if got := bypassProxyForSRVName(tt.name, tt.address); got != tt.want {
			t.Errorf("bypassProxyForSRVName(%q, %q) = %t, want %t", tt.name, tt.address, got, tt.want)
		}
	}
}
