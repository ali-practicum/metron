package config_test

import (
	"testing"

	"github.com/ali-practicum/metron/internal/netaddr"
	"github.com/ali-practicum/metron/internal/server/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFlags(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    config.Config
		wantErr bool
	}{
		{
			name: "defaults",
			want: config.Config{
				Addr: netaddr.NetAddress{
					Host: "localhost",
					Port: "8080",
				},
			},
		},
		{
			name: "custom address",
			args: []string{"-a", "127.0.0.1:9090"},
			want: config.Config{
				Addr: netaddr.NetAddress{
					Host: "127.0.0.1",
					Port: "9090",
				},
			},
		},
		{
			name: "IPv6 address",
			args: []string{"-a", "[::1]:8080"},
			want: config.Config{
				Addr: netaddr.NetAddress{
					Host: "::1",
					Port: "8080",
				},
			},
		},
		{
			name:    "invalid address",
			args:    []string{"-a", "localhost"},
			wantErr: true,
		},
		{
			name:    "missing flag value",
			args:    []string{"-a"},
			wantErr: true,
		},
		{
			name:    "unknown flag",
			args:    []string{"-unknown"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.ParseFlags(tt.args)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, config.Config{}, cfg)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, cfg)
		})
	}
}
