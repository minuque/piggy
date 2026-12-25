package session

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type GenuiState int

const (
	GenuiShown GenuiState = iota
	GenuiWaiting
	GenuiSubmitted
	GenuiDeclined
	GenuiReplied
	GenuiInterrupted
)

type GenuiCard struct {
	CallID  string
	Surface *gateway.GenuiSurface
	Outcome *gateway.GenuiOutcome
	State   GenuiState
	Reply   *ParsedUserMessage
	Images  []gateway.ContentPart
}

var genuiVerbs = map[string][2]func() string{
	gateway.RenderUIToolName:  {locales.GenuiToolShown, locales.GenuiToolShowing},
	gateway.AskWithUIToolName: {locales.GenuiToolAsked, locales.GenuiToolAsking},
}

func describeGenuiTool(entry *ToolCallEntry) *ToolCallEntry {
	verbs, ok := genuiVerbs[entry.ToolName]
	if !ok {
		return entry
	}
	entry.Verb, entry.LiveVerb = verbs[0](), verbs[1]()
	entry.Genui = genuiCardOf(entry)
	if entry.Genui != nil {
		if entry.Genui.Reply != nil {
			entry.Images = nil
		}
		entry.Target = genuiTarget(entry.Genui.Surface)
		return entry
	}
	var in gateway.GenuiSurface
	_ = json.Unmarshal(entry.Input, &in)
	entry.Target = genuiTarget(&in)
	return entry
}

func genuiTarget(surface *gateway.GenuiSurface) string {
	if question := FirstLine(surface.Question); question != "" {
		return question
	}
	return FirstLine(surface.Title)
}

func genuiCardOf(entry *ToolCallEntry) *GenuiCard {
	if entry.IsError {
		return nil
	}
	asks := entry.ToolName == gateway.AskWithUIToolName
	var details gateway.GenuiDetails
	if json.Unmarshal(entry.Details, &details) == nil && details.Genui != nil {
		if details.Genui.Version != gateway.GenuiVersion || !normalizeGenuiElements(details.Genui.Elements) {
			return nil
		}
		card := &GenuiCard{CallID: entry.CallID, Surface: details.Genui}
		if asks {
			card.Outcome = details.Outcome
			card.State = genuiAskState(details.Outcome, entry.Running)
			if card.State == GenuiReplied {
				reply := ParseUserMessage(details.Outcome.Text, len(entry.Images))
				card.Reply, card.Images = &reply, entry.Images
			}
		}
		return card
	}
	if !asks || !entry.cutShort || len(entry.Input) > gateway.GenuiMaxBytes {
		return nil
	}
	var surface gateway.GenuiSurface
	if json.Unmarshal(entry.Input, &surface) != nil || surface.Question == "" || !normalizeGenuiElements(surface.Elements) {
		return nil
	}
	surface.Version = gateway.GenuiVersion
	return &GenuiCard{CallID: entry.CallID, Surface: &surface, State: GenuiInterrupted}
}

func genuiAskState(outcome *gateway.GenuiOutcome, running bool) GenuiState {
	if outcome == nil {
		if running {
			return GenuiWaiting
		}
		return GenuiInterrupted
	}
	switch outcome.Status {
	case gateway.GenuiSubmitted:
		return GenuiSubmitted
	case gateway.GenuiDeclined:
		return GenuiDeclined
	case gateway.GenuiReplied:
		return GenuiReplied
	}
	return GenuiInterrupted
}

func normalizeGenuiElements(elements []gateway.GenuiElement) bool {
	if len(elements) == 0 || len(elements) > gateway.GenuiMaxElements {
		return false
	}
	seen := make(map[string]bool, len(elements))
	for i := range elements {
		el := &elements[i]
		if el.ID == "" {
			el.ID = fmt.Sprintf("e%d", i)
		}
		if el.Type == "" || seen[el.ID] {
			return false
		}
		seen[el.ID] = true
	}
	return true
}

func (c *GenuiCard) row(at int64) TimelineRow {
	return TimelineRow{ID: "genui:" + c.CallID, Role: "genui", Genui: c, Timestamp: at}
}

func SameGenuiSurface(a, b *gateway.GenuiSurface) bool {
	if a == b {
		return true
	}
	return a != nil && b != nil &&
		a.Version == b.Version && a.Title == b.Title && a.Question == b.Question && a.SubmitLabel == b.SubmitLabel &&
		slices.EqualFunc(a.Elements, b.Elements, func(x, y gateway.GenuiElement) bool {
			return x.ID == y.ID && x.Type == y.Type && bytes.Equal(x.Raw, y.Raw)
		})
}

func SameGenuiCard(a, b *GenuiCard) bool {
	if a == b {
		return true
	}
	return a != nil && b != nil && a.CallID == b.CallID && a.State == b.State &&
		reflect.DeepEqual(a.Outcome, b.Outcome) && reflect.DeepEqual(a.Images, b.Images) && SameGenuiSurface(a.Surface, b.Surface)
}
