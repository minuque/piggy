package main

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type el map[string]any

func labPicture() string {
	path := filepath.Join(os.TempDir(), "piggy-designlab", "genui-cover.png")
	img := image.NewRGBA(image.Rect(0, 0, 960, 540))
	for y := range 540 {
		for x := range 960 {
			c := color.RGBA{uint8(39 + x/16), uint8(50 + y/8), uint8(79 + y/6), 255}
			if dx, dy := x-700, y-160; dx*dx+dy*dy < 4900 {
				c = color.RGBA{244, 213, 141, 255}
			} else if y > 330+(x%320-160)*(x%320-160)/200 {
				c = color.RGBA{110, 121, 214, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil {
		return path
	}
	file, err := os.Create(path)
	if err != nil {
		return path
	}
	defer file.Close()
	_ = png.Encode(file, img)
	return path
}

func genuiPair(id, tool string, at int64, surface el, outcome el) (gateway.ContentPart, gateway.TranscriptItem) {
	callPart, res := toolPair(id, tool, at, surface, "Shown to the user.", false)
	surface["version"] = 1
	details := el{"genui": surface}
	if outcome != nil {
		details["outcome"] = outcome
	}
	res.Details, _ = json.Marshal(details)
	return callPart, res
}

func column(label string) el { return el{"label": label} }

func genuiSession() *labSession {
	months := []string{"一月", "二月", "三月", "四月", "五月", "六月"}
	services := make([][]any, 0, 48)
	for i := range 48 {
		services = append(services, []any{"service-" + string(rune('a'+i%26)), 40 + i*37%400, float64(i*13%90) / 10, i%3 != 0})
	}
	charts, chartsRes := genuiPair("gx-charts", gateway.RenderUIToolName, ts(71), el{"title": "上半年概览", "elements": []el{
		{"id": "stats", "type": "row", "children": []string{"s1", "s2", "s3", "s4"}},
		{"id": "s1", "type": "stat", "label": "请求数", "value": "1.28M", "delta": "+12.4%", "tone": "success"},
		{"id": "s2", "type": "stat", "label": "P95 延迟", "value": "184 ms", "delta": "+21 ms", "tone": "warning"},
		{"id": "s3", "type": "stat", "label": "错误率", "value": "0.42%", "delta": "+0.3%", "tone": "danger"},
		{"id": "s4", "type": "stat", "label": "节点", "value": "12"},
		{"id": "pair", "type": "row", "children": []string{"bar", "line"}},
		{"id": "bar", "type": "chart", "kind": "bar", "labels": months, "series": []el{{"name": "网关", "values": []any{120, 132, 101, 134, 90, 230}}, {"name": "桌面", "values": []any{80, -30, 91, 34, nil, 110}}}},
		{"id": "line", "type": "chart", "kind": "line", "unit": "ms", "labels": months, "series": []el{{"name": "P50", "values": []any{42, 48, nil, 51, 47, 44}}, {"name": "P95", "values": []any{160, 171, 168, 190, 176, 184}}}},
		{"id": "stackgroup", "type": "group", "title": "按来源堆叠", "children": []string{"stack", "pie"}},
		{"id": "stack", "type": "chart", "kind": "bar", "stacked": true, "labels": months, "series": []el{{"name": "移动端", "values": []any{1200, 1320, 1010, 1340, 900, 2300}}, {"name": "网页", "values": []any{2200, 1820, 1910, 2340, 2900, 3300}}, {"name": "开放接口", "values": []any{1500, 2320, 2010, 1540, 1900, 3300}}}},
		{"id": "pie", "type": "chart", "kind": "pie", "unit": "次", "labels": []string{"搜索", "直接访问", "外链", "邮件"}, "series": []el{{"name": "来源", "values": []any{1048, 735, 580, 484}}}},
	}}, nil)
	tables, tablesRes := genuiPair("gx-tables", gateway.RenderUIToolName, ts(72), el{"title": "服务清单", "elements": []el{
		{"id": "tabs", "type": "tabs", "tabs": []el{{"label": "对比", "children": []string{"short"}}, {"label": "全部服务", "children": []string{"long"}}, {"label": "说明", "children": []string{"note"}}}},
		{"id": "short", "type": "table", "columns": []el{column("方案"), column("耗时"), column("备注")}, "rows": [][]any{{"内存缓存", 3, "进程内，重启后失效"}, {"Redis", 11, "多实例共享，需要额外部署和监控，网络抖动时延迟会明显升高"}, {"不缓存", 96, nil}}},
		{"id": "long", "type": "table", "columns": []el{column("服务"), {"label": "请求", "align": "end"}, {"label": "错误率", "align": "end"}, column("健康")}, "rows": services},
		{"id": "note", "type": "text", "text": "数据来自 **预发环境**，统计窗口为 `24h`。\n\n- 不含灰度流量\n- 错误率按 5xx 计算"},
	}}, nil)
	media, mediaRes := genuiPair("gx-media", gateway.RenderUIToolName, ts(73), el{"title": "素材", "elements": []el{
		{"id": "shot", "type": "image", "alt": "远山与落日的封面草图", "source": el{"kind": "file", "path": labPicture(), "mimeType": "image/png"}},
		{"id": "lost", "type": "image", "alt": "已被删除的截图", "source": el{"kind": "file", "path": filepath.Join(os.TempDir(), "piggy-designlab", "missing.png"), "mimeType": "image/png"}},
		{"id": "video", "type": "video", "alt": "三十秒的操作演示"},
	}}, nil)
	failedCall, failedRes := toolPair("gx-failed", gateway.RenderUIToolName, ts(73), el{"title": "坏数据", "elements": []el{}}, "elements: at least one element is required", true)
	return &labSession{
		meta: meta("s-genui", "生成式界面：图表与表格", labCwdMain, 2),
		history: []gateway.TranscriptItem{
			userAt("gx-u1", ts(70), "把上半年的数据画出来"),
			assistantAt("gx-a1", ts(71), text("先看总体趋势。"), charts), chartsRes,
			assistantAt("gx-a2", ts(72), text("各服务的明细如下。"), tables), tablesRes,
			assistantAt("gx-a3", ts(73), text("最后是素材。"), failedCall, media), failedRes, mediaRes,
			assistantAt("gx-a4", ts(74), text("六月的峰值来自开放接口。")),
		},
	}
}

func genuiAskSurface(question string) el {
	return el{"title": "缓存方案", "question": question, "elements": []el{
		{"id": "chart", "type": "chart", "kind": "bar", "unit": "ms", "labels": []string{"内存", "Redis", "不缓存"}, "series": []el{{"name": "P95", "values": []any{3, 11, 96}}}},
		{"id": "plan", "type": "choice", "label": "用哪种缓存", "options": []el{{"label": "内存", "description": "最快，重启后失效"}, {"label": "Redis", "description": "多实例共享"}, {"label": "不缓存"}}},
		{"id": "scope", "type": "choice", "label": "覆盖哪些接口", "multiple": true, "required": false, "options": []el{{"label": "列表"}, {"label": "详情"}, {"label": "搜索"}}},
		{"id": "note", "type": "input", "label": "补充说明", "placeholder": "例如过期时间"},
	}}
}

func genuiAskSession() *labSession {
	history := []gateway.TranscriptItem{userAt("ga-u1", ts(75), "给接口加缓存")}
	for _, sample := range []struct {
		id       string
		question string
		outcome  el
	}{
		{"submitted", "按压测结果选哪种方案？", el{"status": "submitted", "values": el{"plan": el{"kind": "choice", "selected": []string{"Redis"}}, "scope": el{"kind": "choice", "selected": []string{"列表", "搜索"}}}}},
		{"declined", "要不要先灰度？", el{"status": "declined"}},
		{"replied", "预热策略怎么定？", el{"status": "replied", "text": "先别预热，上线观察一天再说。"}},
	} {
		part, res := genuiPair("ga-"+sample.id, gateway.AskWithUIToolName, ts(76), genuiAskSurface(sample.question), sample.outcome)
		history = append(history, assistantAt("ga-a-"+sample.id, ts(76), part), res)
	}
	waiting, waitingRes := genuiPair("ga-waiting", gateway.AskWithUIToolName, ts(78), genuiAskSurface("过期时间定多久？"), nil)
	waitingRes.Status = "running"
	return &labSession{
		meta:  withAwaiting(meta("s-genui-ask", "生成式界面：提问卡片各状态", labCwdMain, 2)),
		phase: "turn",
		history: append(history,
			assistantAt("ga-a-lost", ts(77), call("ga-lost", gateway.AskWithUIToolName, genuiAskSurface("网关重启前问到一半的问题"))),
			assistantAt("ga-a-waiting", ts(78), text("还差最后一个问题。"), waiting), waitingRes,
		),
	}
}
