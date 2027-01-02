package config_test

import (
	"testing"

	"github.com/ali-practicum/metron/internal/agent/config"
	"github.com/ali-practicum/metron/internal/netaddr"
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
				PollInterval:   2,
				ReportInterval: 10,
			},
		},
		{
			name: "custom flags",
			args: []string{
				"-a", "127.0.0.1:9090",
				"-p", "5",
				"-r", "20",
			},
			want: config.Config{
				Addr: netaddr.NetAddress{
					Host: "127.0.0.1",
					Port: "9090",
				},
				PollInterval:   5,
				ReportInterval: 20,
			},
		},
		{
			name: "override poll interval only",
			args: []string{"-p", "5"},
			want: config.Config{
				Addr: netaddr.NetAddress{
					Host: "localhost",
					Port: "8080",
				},
				PollInterval:   5,
				ReportInterval: 10,
			},
		},
		{
			name:    "invalid address",
			args:    []string{"-a", "localhost"},
			wantErr: true,
		},
		{
			name:    "invalid poll interval",
			args:    []string{"-p", "abc"},
			wantErr: true,
		},
		{
			name:    "invalid report interval",
			args:    []string{"-r", "abc"},
			wantErr: true,
		},
		{
			name:    "missing flag value",
			args:    []string{"-p"},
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
