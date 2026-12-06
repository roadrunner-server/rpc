package rpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/roadrunner-server/tcplisten"
)

// Config defines RPC service config.
type Config struct {
	// Listen configures one or more RPC listen addresses (tcp://host:port or unix://file.sock).
	Listen     tcplisten.Addresses          `mapstructure:"listen"`
	UnixSocket *tcplisten.UnixSocketOptions `mapstructure:"unix_socket"`
}

// InitDefaults allows init blank config with a pre-defined set of default values.
func (c *Config) InitDefaults() {
	if c.Listen.IsEmpty() {
		c.Listen = tcplisten.NewAddresses("tcp://127.0.0.1:6001")
	}
}

// dsn is a parsed "scheme://address" RPC listen string.
type dsn struct {
	scheme string
	addr   string
}

// parseDSN splits a "scheme://address" listen string into its scheme and
// address. It errors unless the string contains exactly one "://" separator.
func parseDSN(listen string) (dsn, error) {
	scheme, addr, ok := strings.Cut(listen, "://")
	if !ok || strings.Contains(addr, "://") {
		return dsn{}, errors.New("invalid socket DSN (tcp://:6001, unix://file.sock)")
	}
	return dsn{scheme: scheme, addr: addr}, nil
}

// Valid returns nil if config is valid.
func (c *Config) Valid() error {
	if err := tcplisten.ValidateAddresses(c.Listen.Slice()); err != nil {
		return err
	}
	for _, addr := range c.Listen.Slice() {
		if _, err := parseDSN(addr); err != nil {
			return err
		}
	}
	if err := c.UnixSocket.ValidateAddresses(c.Listen.Slice()); err != nil {
		return fmt.Errorf("rpc.unix_socket: %w", err)
	}
	return nil
}

// Listeners creates listeners for every configured RPC address.
func (c *Config) Listeners() ([]net.Listener, error) {
	return tcplisten.CreateListenersWithOptions(c.Listen.Slice(), c.UnixSocket)
}

// Listener creates a listener for the first configured RPC address.
func (c *Config) Listener() (net.Listener, error) {
	return tcplisten.CreateListenerWithOptions(c.Listen.First(), c.UnixSocket)
}

// Dialer connects to the first reachable configured RPC listen address.
func (c *Config) Dialer() (net.Conn, error) {
	addrs := c.Listen.Slice()
	if len(addrs) == 0 {
		return nil, errors.New("invalid socket DSN (tcp://:6001, unix://file.sock)")
	}

	var errs []error
	var d net.Dialer
	for _, addr := range addrs {
		parsed, err := parseDSN(addr)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		conn, err := d.DialContext(context.Background(), parsed.scheme, parsed.addr)
		if err == nil {
			return conn, nil
		}
		errs = append(errs, err)
	}
	return nil, errors.Join(errs...)
}
