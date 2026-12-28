//go:build e2e

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	_ "github.com/egoist/mygo/plugins/automation"
)

type controlRequest struct {
	Page   string `json:"page"`
	Theme  string `json:"theme"`
	Part   string `json:"part"`
	Bare   *bool  `json:"bare"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Quit   bool   `json:"quit"`
}

func installHeadless() error {
	apptest.Install()
	return nil
}

func startLabControl(addr string) error {
	target := strings.TrimPrefix(addr, "tcp:")
	host, _, err := net.SplitHostPort(target)
	if err != nil {
		return fmt.Errorf("无效的 -control 地址 %q: %w", addr, err)
	}
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return fmt.Errorf("-control 只允许监听回环地址，收到 %q", host)
	}
	ln, err := net.Listen("tcp", target)
	if err != nil {
		return err
	}
	mygo.App.OnQuit(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go serveLabControl(conn)
		}
	}()
	return nil
}

func serveLabControl(conn net.Conn) {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	enc := json.NewEncoder(conn)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req controlRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(controlResponse{Error: err.Error()})
			continue
		}
		if req.Quit {
			_ = enc.Encode(controlResponse{OK: true})
			go mygo.RunOnMain(func() { mygo.App.Quit() })
			return
		}
		var resp controlResponse
		var handleErr error
		mygo.RunOnMain(func() {
			if activeShell == nil {
				handleErr = errors.New("当前窗口不支持控制切换")
				return
			}
			resp, handleErr = activeShell.applyControl(req.Page, req.Theme, req.Part, req.Bare, req.Width, req.Height)
		})
		if handleErr != nil {
			_ = enc.Encode(controlResponse{Error: handleErr.Error()})
			continue
		}
		_ = enc.Encode(resp)
	}
}
