package main

import (
	"testing"

	"golang.org/x/sys/unix"
)

func TestParseIPFlag(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  string
		wantNoDAD bool
		wantErr   bool
	}{
		{
			name:      "IPv4 plain",
			input:     "192.168.111.2",
			expected:  "192.168.111.2/32",
			wantNoDAD: false,
		},
		{
			name:      "IPv6 plain",
			input:     "fd00:cafe::2",
			expected:  "fd00:cafe::2/128",
			wantNoDAD: true,
		},
		{
			name:      "IPv4 CIDR",
			input:     "192.168.111.2/24",
			expected:  "192.168.111.2/24",
			wantNoDAD: false,
		},
		{
			name:      "IPv6 CIDR",
			input:     "fd00:cafe::2/64",
			expected:  "fd00:cafe::2/64",
			wantNoDAD: true,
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
				gotNoDAD := addr.Flags&unix.IFA_F_NODAD != 0
				if gotNoDAD != tt.wantNoDAD {
					t.Errorf("parseIPFlag() IFA_F_NODAD = %v, want %v (flags=%#x)", gotNoDAD, tt.wantNoDAD, addr.Flags)
				}
			}
			if got != tt.expected {
				t.Errorf("parseIPFlag() = %q, want %q", got, tt.expected)
			}
		})
	}
}
