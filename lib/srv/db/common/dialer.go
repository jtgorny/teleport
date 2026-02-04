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
	"errors"
	"net"
	"strings"
	"syscall"
)

// DialContextFunc defines the function signature used by net.Dialer.DialContext.
type DialContextFunc func(ctx context.Context, network, address string) (net.Conn, error)

// DialContextFuncAdapter adapts a DialContextFunc into a type that satisfies
// dialer interfaces expecting a DialContext method (e.g. mongo driver's ContextDialer).
type DialContextFuncAdapter struct {
	Dial DialContextFunc
}

// DialContext implements a DialContext method on DialContextFuncAdapter.
func (d DialContextFuncAdapter) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return d.Dial(ctx, network, address)
}

// WithIPv4Fallback wraps a dialer with IPv4 fallback when an IPv6 dial fails
// due to network reachability errors.
func WithIPv4Fallback(dial DialContextFunc) DialContextFunc {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		conn, err := dial(ctx, network, address)
		if err == nil {
			return conn, nil
		}
		if !shouldFallbackToIPv4(err, network, address) {
			return nil, err
		}
		return dial(ctx, "tcp4", address)
	}
}

func shouldFallbackToIPv4(err error, network, address string) bool {
	if network != "tcp" {
		return false
	}
	if isIPv6LiteralAddress(address) {
		return false
	}
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		return false
	}
	tcpAddr, ok := opErr.Addr.(*net.TCPAddr)
	if !ok || tcpAddr == nil || tcpAddr.IP == nil || tcpAddr.IP.To4() != nil {
		return false
	}
	return isIPv6Unreachable(opErr.Err)
}

func isIPv6Unreachable(err error) bool {
	return errors.Is(err, syscall.ENETUNREACH) ||
		errors.Is(err, syscall.EHOSTUNREACH) ||
		errors.Is(err, syscall.EADDRNOTAVAIL)
}

func isIPv6LiteralAddress(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	host = strings.TrimPrefix(host, "[")
	host = strings.TrimSuffix(host, "]")
	ip := net.ParseIP(host)
	return ip != nil && ip.To4() == nil
}
