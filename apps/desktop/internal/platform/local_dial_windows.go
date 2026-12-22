//go:build windows

package platform

import (
	"errors"
	"io"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

const pipeBusyRetry = 50 * time.Millisecond

func DialLocal(address string, deadline time.Time) (io.ReadWriteCloser, error) {
	const flags = os.O_RDWR | windows.O_FILE_FLAG_OVERLAPPED | windows.SECURITY_SQOS_PRESENT | windows.SECURITY_ANONYMOUS
	for {
		conn, err := os.OpenFile(address, flags, 0)
		if err == nil {
			return conn, conn.SetDeadline(deadline)
		}
		if !errors.Is(err, windows.ERROR_PIPE_BUSY) || time.Now().After(deadline) {
			return nil, err
		}
		time.Sleep(pipeBusyRetry)
	}
}
