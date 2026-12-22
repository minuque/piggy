//go:build !windows

package platform

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"syscall"
	"time"
)

func DialLocal(address string, deadline time.Time) (io.ReadWriteCloser, error) {
	conn, err := net.DialTimeout("unix", address, time.Until(deadline))
	if errors.Is(err, syscall.ECONNREFUSED) {
		return nil, fmt.Errorf("%w: %w", fs.ErrNotExist, err)
	}
	if err != nil {
		return nil, err
	}
	return conn, conn.SetDeadline(deadline)
}
