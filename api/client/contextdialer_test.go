package client

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gravitational/teleport/api/defaults"
)

func TestWrapIPMode(t *testing.T) {
	cases := []struct {
		name     string
		ipMode   string
		expected string
	}{
		{name: "auto", ipMode: defaults.IPModeAuto, expected: "tcp"},
		{name: "ipv4", ipMode: defaults.IPModeIPv4, expected: "tcp4"},
		{name: "ipv6", ipMode: defaults.IPModeIPv6, expected: "tcp6"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotNetwork string
			base := ContextDialerFunc(func(ctx context.Context, network, addr string) (net.Conn, error) {
				gotNetwork = network
				clientConn, serverConn := net.Pipe()
				_ = serverConn.Close()
				return clientConn, nil
			})

			dialer := WrapIPMode(base, tc.ipMode)
			conn, err := dialer.DialContext(context.Background(), "tcp", "example.com:1234")
			require.NoError(t, err)
			require.Equal(t, tc.expected, gotNetwork)
			require.NoError(t, conn.Close())
		})
	}
}
