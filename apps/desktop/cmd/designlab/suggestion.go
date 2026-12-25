package main

import (
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const labSuggestDelay = 900 * time.Millisecond

func (c *labClient) suggestNext(sessionID string) {
	time.AfterFunc(labSuggestDelay, func() {
		c.mu.Lock()
		s, err := c.session(sessionID)
		if err != nil || s.phase != "idle" || len(s.nextSuggestions) == 0 {
			c.mu.Unlock()
			return
		}
		text := s.nextSuggestions[0]
		s.nextSuggestions = append(s.nextSuggestions[1:], text)
		s.suggestion = &gateway.PromptSuggestion{ID: c.nextID("suggest"), Text: text}
		c.mu.Unlock()
		c.emitSnapshot(sessionID)
	})
}

func suggestionSession(id, name, ask, answer, suggestion string, minutesAgo int, next ...string) *labSession {
	s := &labSession{
		meta: meta(id, name, labCwdMain, minutesAgo),
		history: []gateway.TranscriptItem{
			userAt(id+"-u1", ts(100), ask),
			assistantAt(id+"-a1", ts(101), text(answer)),
		},
		nextSuggestions: next,
	}
	if suggestion != "" {
		s.suggestion = &gateway.PromptSuggestion{ID: id + "-suggest", Text: suggestion}
	}
	return s
}

func suggestionWorld() labWorld {
	w := emptyWorld()
	w.sessions = []*labSession{
		suggestionSession("s-suggest-short", "短建议",
			"把输入框的 Tab 判断挪到补全菜单后面",
			"改好了：菜单打开时 Tab 选中菜单项，其余情况才接受建议。单测已通过，e2e 还没跑。",
			"跑一遍 e2e，过了就提交", 1,
			"看下 diff，没问题就 push", "顺便把 CHANGELOG 补上", "跑一遍 e2e，过了就提交"),
		suggestionSession("s-suggest-long", "超长建议",
			"排查一下长会话滚动掉帧",
			"定位到两处：代码块每帧重复量高度，图片解码在主线程。先修了前者，后者还没动。",
			"把图片解码也挪到后台线程，然后用同一份长会话夹具重新跑一次滚动基准，对比修复前后的帧耗时，确认没有回退之后再提交", 6,
			"再跑一次基准确认没有回退"),
		suggestionSession("s-suggest-none", "没有建议",
			"谢谢，先这样",
			"好的，需要时再叫我。",
			"", 12),
	}
	return w
}
