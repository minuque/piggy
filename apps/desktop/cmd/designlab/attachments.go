package main

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const labStageDelay = 600 * time.Millisecond

func (c *labClient) takeStagedLocked(batch string) []gateway.QueuedAttachment {
	atts := c.staged[batch]
	delete(c.staged, batch)
	if atts == nil {
		return []gateway.QueuedAttachment{}
	}
	return atts
}

func labUserItem(sessionID, id, text string, atts []gateway.QueuedAttachment) gateway.TranscriptItem {
	if len(atts) > 0 {
		lines := make([]string, len(atts))
		for i, a := range atts {
			lines[i] = fmt.Sprintf("- %s — %s — %d", a.Name, a.MimeType, a.Size)
		}
		block := "<attached_files>\n" + strings.Join(lines, "\n") + "\n</attached_files>"
		if text != "" {
			text += "\n\n" + block
		} else {
			text = block
		}
	}
	it := userItem(id, text)
	for _, a := range atts {
		if strings.HasPrefix(a.MimeType, "image/") {
			it.Content = append(it.Content, gateway.ContentPart{
				Type:     "image",
				Data:     fmt.Sprintf("/api/v1/platform/transcript/image?sessionId=%s&itemId=%s&index=%d", url.QueryEscape(sessionID), url.QueryEscape(id), len(it.Content)),
				MimeType: a.MimeType,
			})
		}
	}
	return it
}
