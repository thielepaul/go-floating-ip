package main

import (
	"testing"
)

func TestParseIPFlag(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		wantErr  bool
	}{
		{
			name:     "IPv4 plain",
			input:    "192.168.111.2",
			expected: "192.168.111.2/32",
		},
		{
			name:     "IPv6 plain",
			input:    "fd00:cafe::2",
			expected: "fd00:cafe::2/128",
		},
		{
			name:     "IPv4 CIDR",
			input:    "192.168.111.2/24",
			expected: "192.168.111.2/24",
		},
		{
			name:     "IPv6 CIDR",
			input:    "fd00:cafe::2/64",
			expected: "fd00:cafe::2/64",
		},
		{
			name:     "Empty",
			input:    "",
			expected: "<nil>",
		},
		{
			name:    "Invalid",
			input:   "not-an-ip",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, err := parseIPFlag(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseIPFlag() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			var got string
			if addr == nil {
				got = "<nil>"
			} else {
				got = addr.String()
			}
			if got != tt.expected {
				t.Errorf("parseIPFlag() = %q, want %q", got, tt.expected)
			}
		})
	}
}
