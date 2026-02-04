/*
 * Teleport
 * Copyright (C) 2025  Gravitational, Inc.
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 */

package common

import (
	"context"
	"net"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

type dialRecorder struct {
	calls []string
}

func (d *dialRecorder) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	d.calls = append(d.calls, network)
	if network == "tcp4" {
		c1, c2 := net.Pipe()
		_ = c2.Close()
		return c1, nil
	}
	return nil, &net.OpError{
		Op:   "dial",
		Net:  network,
		Addr: &net.TCPAddr{IP: net.ParseIP("2600::1"), Port: 5432},
		Err:  syscall.ENETUNREACH,
	}
}

func TestWithIPv4Fallback(t *testing.T) {
	recorder := &dialRecorder{}
	dial := WithIPv4Fallback(recorder.DialContext)
	conn, err := dial(context.Background(), "tcp", "db.example.com:5432")
	require.NoError(t, err)
	require.NotNil(t, conn)
	require.Equal(t, []string{"tcp", "tcp4"}, recorder.calls)
	_ = conn.Close()
}

func TestWithIPv4FallbackSkipsIPv4Addr(t *testing.T) {
	dial := WithIPv4Fallback(func(ctx context.Context, network, address string) (net.Conn, error) {
		return nil, &net.OpError{
			Op:   "dial",
			Net:  network,
			Addr: &net.TCPAddr{IP: net.ParseIP("192.0.2.1"), Port: 5432},
			Err:  syscall.ENETUNREACH,
		}
	})
	conn, err := dial(context.Background(), "tcp", "db.example.com:5432")
	require.Error(t, err)
	require.Nil(t, conn)
}

func TestWithIPv4FallbackSkipsNonReachabilityErrors(t *testing.T) {
	recorder := &dialRecorder{}
	dial := WithIPv4Fallback(func(ctx context.Context, network, address string) (net.Conn, error) {
		recorder.calls = append(recorder.calls, network)
		return nil, &net.OpError{
			Op:   "dial",
			Net:  network,
			Addr: &net.TCPAddr{IP: net.ParseIP("2600::1"), Port: 5432},
			Err:  syscall.ECONNREFUSED,
		}
	})
	conn, err := dial(context.Background(), "tcp", "db.example.com:5432")
	require.Error(t, err)
	require.Nil(t, conn)
	require.Equal(t, []string{"tcp"}, recorder.calls)
}

func TestWithIPv4FallbackSkipsIPv6Literal(t *testing.T) {
	recorder := &dialRecorder{}
	dial := WithIPv4Fallback(func(ctx context.Context, network, address string) (net.Conn, error) {
		recorder.calls = append(recorder.calls, network)
		return nil, &net.OpError{
			Op:   "dial",
			Net:  network,
			Addr: &net.TCPAddr{IP: net.ParseIP("2600::1"), Port: 5432},
			Err:  syscall.ENETUNREACH,
		}
	})
	conn, err := dial(context.Background(), "tcp", "[2600::1]:5432")
	require.Error(t, err)
	require.Nil(t, conn)
	require.Equal(t, []string{"tcp"}, recorder.calls)
}
