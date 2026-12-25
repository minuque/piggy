package main

import (
	"errors"
	"log"
	"time"

	"github.com/minuque/piggy/apps/desktop/internal/platform"
	appruntime "github.com/minuque/piggy/apps/desktop/internal/runtime"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui"
)

const stableConnection = time.Minute

var recoveryDelays = []time.Duration{0, time.Second, 2 * time.Second, 4 * time.Second}

func (a *AppController) connectGateway() (appruntime.GatewayInfo, error) {
	a.gatewayLink.Lock()
	defer a.gatewayLink.Unlock()

	info, report, err := a.ensureGateway()
	a.installer.SetReport(report)
	if err != nil {
		return info, err
	}
	a.runtimePaths().RemoveUnused(info.Entry)
	a.piUpdater.SyncReady(info)

	a.mu.Lock()
	replaced := a.gateway != nil && a.gateway.PID != info.PID
	a.gateway = &info
	a.connectedAt = time.Now()
	wb := a.workbench
	a.mu.Unlock()
	wb.ConnectClient(nativeui.NewWSGatewayClient(info.Origin(), info.LaunchToken), replaced)
	return info, nil
}

func (a *AppController) ensureGateway() (appruntime.GatewayInfo, appruntime.PreflightReport, error) {
	platform.RefreshSystemPath()
	a.mu.Lock()
	onOutdated := a.workbench.SetGatewayOutdated
	a.mu.Unlock()

	if nodePath, err := appruntime.ResolveNodeExecutable(); err == nil {
		info, err := appruntime.EnsureGateway(nodePath, a.runtimePaths(), onOutdated)
		if err == nil {
			return info, readyReport(info), nil
		}
		log.Printf("gateway start failed, running preflight: %v", err)
	}
	nodePath, report := appruntime.RunPreflight(a.runtimePaths())
	if !report.OK {
		return appruntime.GatewayInfo{}, report, errors.New(locales.RuntimeNotReady())
	}
	info, err := appruntime.EnsureGateway(nodePath, a.runtimePaths(), onOutdated)
	if err != nil {
		report.OK = false
		report.Checks = append(report.Checks, appruntime.RuntimeCheckItem{
			ID:      "pi",
			OK:      false,
			Summary: locales.GatewayStartFailed(),
			Detail:  err.Error(),
		})
		return info, report, err
	}
	return info, readyReport(info), nil
}

func readyReport(info appruntime.GatewayInfo) appruntime.PreflightReport {
	return appruntime.PreflightReport{
		OK:          true,
		NodeVersion: info.NodeVersion,
		NodePath:    info.NodePath,
		Checks: []appruntime.RuntimeCheckItem{
			{ID: "node", OK: true, Summary: "Node " + info.NodeVersion, Detail: info.NodePath},
			{ID: "pi", OK: true, Summary: "Pi " + info.PiVersion, Detail: info.PiRoot},
		},
	}
}

func (a *AppController) recoverGateway(manual bool) {
	a.mu.Lock()
	if manual || time.Since(a.connectedAt) > stableConnection {
		a.recoveries = 0
	}
	wb := a.workbench
	a.mu.Unlock()

	go func() {
		err := errors.New(locales.GatewayStartFailed())
		for {
			a.mu.Lock()
			attempt := a.recoveries
			a.recoveries++
			a.mu.Unlock()
			if attempt >= len(recoveryDelays) {
				wb.ShowConnectionLost(err.Error())
				return
			}
			time.Sleep(recoveryDelays[attempt])
			if _, err = a.connectGateway(); err == nil {
				return
			}
			log.Printf("gateway recovery attempt %d failed: %v", attempt+1, err)
		}
	}()
}

func (a *AppController) restartGatewayForPiUpdate() (appruntime.GatewayInfo, error) {
	a.mu.Lock()
	wb := a.workbench
	a.mu.Unlock()
	wb.DetachClient()
	if err := appruntime.StopGateway(); err != nil {
		return appruntime.GatewayInfo{}, err
	}
	return a.connectGateway()
}
