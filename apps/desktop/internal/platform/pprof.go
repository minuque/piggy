//go:build pprof

package platform

import (
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"strings"
)

func init() {
	addr := strings.TrimSpace(os.Getenv("PIGGY_PPROF"))
	if addr == "" {
		addr = "127.0.0.1:6061"
	}
	go func() {
		log.Printf("pprof: http://%s/debug/pprof/", addr)
		log.Print(http.ListenAndServe(addr, nil))
	}()
}
