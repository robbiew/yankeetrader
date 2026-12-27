//go:build linux || darwin

package main

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// ViSiON/3 advertises its Unix socketpair separately from Door32's unused
// communication handle. Do not interpret drop-file values as descriptors.
func doorSocket() (func(), error) {
	value := os.Getenv("DOOR_SOCKET_FD")
	if value == "" {
		return func() {}, nil
	}
	if value != "3" {
		return nil, fmt.Errorf("unsupported DOOR_SOCKET_FD (expected 3)")
	}
	const fd = 3
	kind, err := unix.GetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_TYPE)
	if err != nil || kind != unix.SOCK_STREAM {
		return nil, fmt.Errorf("DOOR_SOCKET_FD must be a stream socket")
	}
	peer, err := unix.Getpeername(fd)
	if _, ok := peer.(*unix.SockaddrUnix); err != nil || !ok {
		return nil, fmt.Errorf("DOOR_SOCKET_FD requires a connected Unix socketpair")
	}
	// GoDoors' Unix transport selects these files before starting its input
	// pump. Leave diagnostics on stderr and close only the child's endpoint.
	socket := os.NewFile(fd, "door-socket")
	if socket == nil {
		return nil, fmt.Errorf("invalid door socket")
	}
	in, out := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = socket, socket
	return func() { os.Stdin, os.Stdout = in, out; socket.Close() }, nil
}
