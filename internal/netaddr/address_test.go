package netaddr_test

import (
	"testing"

	"github.com/ali-practicum/metron/internal/netaddr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNetAddressString(t *testing.T) {
	tests := []struct {
		name string
		addr netaddr.NetAddress
		want string
	}{
		{
			name: "hostname",
			addr: netaddr.NetAddress{Host: "localhost", Port: "8080"},
			want: "localhost:8080",
		},
		{
			name: "IPv4",
			addr: netaddr.NetAddress{Host: "127.0.0.1", Port: "8080"},
			want: "127.0.0.1:8080",
		},
		{
			name: "IPv6",
			addr: netaddr.NetAddress{Host: "::1", Port: "8080"},
			want: "[::1]:8080",
		},
		{
			name: "empty host",
			addr: netaddr.NetAddress{Host: "", Port: "8080"},
			want: ":8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.addr.String())
		})
	}
}

func TestNetAddressSet(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    netaddr.NetAddress
		wantErr bool
	}{
		{
			name:  "hostname",
			input: "localhost:8080",
			want:  netaddr.NetAddress{Host: "localhost", Port: "8080"},
		},
		{
			name:  "IPv4",
			input: "127.0.0.1:9090",
			want:  netaddr.NetAddress{Host: "127.0.0.1", Port: "9090"},
		},
		{
			name:  "IPv6",
			input: "[::1]:8080",
			want:  netaddr.NetAddress{Host: "::1", Port: "8080"},
		},
		{
			name:  "empty host",
			input: ":8080",
			want:  netaddr.NetAddress{Host: "", Port: "8080"},
		},
		{
			name:  "zero port",
			input: "localhost:0",
			want:  netaddr.NetAddress{Host: "localhost", Port: "0"},
		},
		{
			name:  "maximum port",
			input: "localhost:65535",
			want:  netaddr.NetAddress{Host: "localhost", Port: "65535"},
		},
		{
			name:  "port normalization",
			input: "localhost:08080",
			want:  netaddr.NetAddress{Host: "localhost", Port: "8080"},
		},
		{
			name:    "missing port",
			input:   "localhost",
			wantErr: true,
		},
		{
			name:    "negative port",
			input:   "localhost:-1",
			wantErr: true,
		},
		{
			name:    "port out of range",
			input:   "localhost:65536",
			wantErr: true,
		},
		{
			name:    "unbracketed IPv6",
			input:   "::1:8080",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initial := netaddr.NetAddress{
				Host: "localhost",
				Port: "9090",
			}

			addr := initial
			err := addr.Set(tt.input)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, initial, addr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, addr)
		})
	}
}
