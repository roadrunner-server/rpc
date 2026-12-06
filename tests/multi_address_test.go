//go:build linux || darwin || freebsd

package rpc

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"

	"tests/helpers"

	"github.com/stretchr/testify/require"
)

func TestMultiAddressServe(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "rr-rpc-multi-")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })

	addr4 := freeTCPAddr(t, "tcp4", "127.0.0.1:0")
	sockPath := filepath.Join(dir, "rpc.sock")
	targets := []struct {
		dsn     string
		network string
		addr    string
	}{
		{dsn: "tcp://" + addr4, network: "tcp", addr: addr4},
		{dsn: "unix://" + sockPath, network: "unix", addr: sockPath},
	}

	if ln6, err6 := new(net.ListenConfig).Listen(t.Context(), "tcp6", "[::1]:0"); err6 == nil {
		addr6 := ln6.Addr().String()
		_ = ln6.Close()
		targets = append(targets, struct {
			dsn     string
			network string
			addr    string
		}{dsn: "tcp://" + addr6, network: "tcp", addr: addr6})
	}

	var listenYAML string
	for _, target := range targets {
		listenYAML += fmt.Sprintf("    - %q\n", target.dsn)
	}

	contents := fmt.Sprintf(`version: "3"
rpc:
  listen:
%s  unix_socket:
    mode: "0660"
`, listenYAML)
	cfgPath := filepath.Join(t.TempDir(), ".rr.yaml")
	require.NoError(t, os.WriteFile(cfgPath, []byte(contents), 0o600))

	stop := helpers.Start(t, cfgPath, rpcPlugins(), helpers.WithTCPProbe(addr4))

	info, err := os.Stat(sockPath)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o660), info.Mode().Perm())

	for _, target := range targets {
		client := helpers.NewRPCClient(t, target.network, target.addr)
		var got string
		require.NoError(t, client.Call("rpc_test.plugin1.Hello", target.network, &got))
		require.Equal(t, "Hello, username: "+target.network, got)
	}

	stop()
	require.NoFileExists(t, sockPath)
}

func freeTCPAddr(t *testing.T, network, address string) string {
	t.Helper()
	ln, err := new(net.ListenConfig).Listen(t.Context(), network, address)
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}
