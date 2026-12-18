//go:build !windows

package discovery

import "syscall"

// reuseAddrControl enables SO_REUSEADDR so a fast-restarting server can rebind UDP socket immediately.
func reuseAddrControl(network, address string, c syscall.RawConn) error {
	var setErr error
	_ = c.Control(func(fd uintptr) {
		setErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
	})
	return setErr
}
