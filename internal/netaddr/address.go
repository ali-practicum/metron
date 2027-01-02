package netaddr

import (
	"flag"
	"net"
	"strconv"
)

type NetAddress struct {
	Host string
	Port string
}

var _ flag.Value = (*NetAddress)(nil)

func (a NetAddress) String() string {
	return net.JoinHostPort(a.Host, a.Port)
}

func (a *NetAddress) Set(s string) error {
	host, port, err := net.SplitHostPort(s)

	if err != nil {
		return err
	}

	portNumber, err := net.LookupPort("tcp", port)

	if err != nil {
		return err
	}

	a.Host = host
	a.Port = strconv.Itoa(portNumber)
	return nil
}
