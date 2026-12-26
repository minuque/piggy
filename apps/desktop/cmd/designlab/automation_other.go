//go:build !e2e

package main

import "errors"

func installHeadless() error {
	return errors.New("-headless 只在带 -tags e2e 的构建里可用")
}
