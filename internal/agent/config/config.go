package config

import "github.com/ali-practicum/metron/internal/netaddr"

type Config struct {
	Addr           netaddr.NetAddress
	PollInterval   int
	ReportInterval int
}
