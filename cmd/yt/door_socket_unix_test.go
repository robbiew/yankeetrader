//go:build linux || darwin

package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestDoorSocket(t *testing.T) {
	if mode := os.Getenv("YT_TEST_SOCKET_CHILD"); mode != "" {
		in, out := os.Stdin, os.Stdout
		restore, err := doorSocket()
		if mode == "reject" {
			if err == nil {
				t.Fatal("accepted non-socket")
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			restore()
			if in != os.Stdin || out != os.Stdout {
				t.Error("stdio not restored")
			}
		}()
		var b [4]byte
		if _, err := io.ReadFull(os.Stdin, b[:]); err != nil || string(b[:]) != "ping" {
			t.Fatal(err)
		}
		if _, err := os.Stdout.WriteString("pong"); err != nil {
			t.Fatal(err)
		}
		if in == os.Stdin || out == os.Stdout {
			t.Fatal("unchanged stdio")
		}
		return
	}
	t.Setenv("DOOR_SOCKET_FD", "")
	restore, err := doorSocket()
	if err != nil {
		t.Fatal(err)
	}
	restore()
	t.Setenv("DOOR_SOCKET_FD", "1")
	if _, e := doorSocket(); e == nil {
		t.Fatal("accepted stdout")
	}
	t.Setenv("DOOR_SOCKET_FD", "3")
	run := func(file *os.File, mode string) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDoorSocket$")
		cmd.ExtraFiles = []*os.File{file}
		cmd.Env = append(os.Environ(), "YT_TEST_SOCKET_CHILD="+mode)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%v %s", e, out)
		}
	}
	f, e := os.CreateTemp(t.TempDir(), "regular")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	run(f, "reject")
	pair, e := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if e != nil {
		t.Fatal(e)
	}
	peer := os.NewFile(uintptr(pair[0]), "parent")
	defer peer.Close()
	child := os.NewFile(uintptr(pair[1]), "child")
	defer child.Close()
	if _, e := peer.WriteString("ping"); e != nil {
		t.Fatal(e)
	}
	run(child, "echo")
	child.Close()
	var buf [4]byte
	if _, e := io.ReadFull(peer, buf[:]); e != nil || string(buf[:]) != "pong" {
		t.Fatalf("reply %q %v", buf, e)
	}
}
