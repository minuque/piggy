package nativeui

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/onboarding"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
	"github.com/minuque/piggy/apps/desktop/nativeui/telemetry"
)

type GatewayClient = gateway.GatewayClient
type WSGatewayClient = gateway.WSGatewayClient
type RuntimeCheck = onboarding.RuntimeCheck
type RuntimeLog = onboarding.RuntimeLog
type RuntimeStatus = onboarding.RuntimeStatus
type RuntimeSetupPort = onboarding.RuntimeSetupPort
type AppUpdateInfo = settings.AppUpdateInfo
type UpdaterPort = settings.UpdaterPort
type PiUpdateInfo = settings.PiUpdateInfo
type PiUpdaterPort = settings.PiUpdaterPort
type ProcessUsage = telemetry.Usage
type ProcessUsageFunc = telemetry.UsageFunc

func NewWSGatewayClient(origin, token string) *WSGatewayClient {
	return gateway.NewWSGatewayClient(origin, token)
}
