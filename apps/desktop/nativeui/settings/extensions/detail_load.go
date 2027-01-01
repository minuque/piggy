package extensions

import (
	"context"
	"net/http"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

func fetchDetail[T any](ctx context.Context, client gateway.GatewayClient, path string) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	var resp T
	err := client.DoJSON(ctx, http.MethodGet, path, nil, &resp)
	return resp, err
}

func viewDetailLoad(key string, skeleton kit.SkeletonKind, content func()) {
	ui.Errored(func(err error, reset func()) {
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         key + "-failed",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFailed,
			Figure:      hairline.Query,
			Title:       locales.EmptyDetailFailedTitle(),
			Description: kit.FriendlyErrorDesc(err.Error(), locales.EmptyDetailFailedDesc()),
			Detail:      err.Error(),
			DetailLabel: locales.EmptyDetails(),
			Primary:     &kit.EmptyAction{Label: locales.CommonRetry(), Key: key + "-retry", Retry: true, OnClick: reset},
		})
	}, func() {
		ui.Loading(func() { kit.Skeleton(skeleton) }, content)
	})
}
