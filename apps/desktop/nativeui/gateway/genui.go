package gateway

import "encoding/json"

const (
	RenderUIToolName  = "render_ui"
	AskWithUIToolName = "ask_with_ui"

	GenuiVersion     = 1
	GenuiMaxElements = 40
	GenuiMaxBytes    = 64 << 10
)

const (
	GenuiSubmitted   = "submitted"
	GenuiDeclined    = "declined"
	GenuiReplied     = "replied"
	GenuiInterrupted = "interrupted"
)

const (
	GenuiValueChoice = "choice"
	GenuiValueText   = "text"
)

type GenuiElement struct {
	ID   string
	Type string
	Alt  string
	Raw  json.RawMessage
}

func (e *GenuiElement) UnmarshalJSON(data []byte) error {
	var head struct {
		ID   string `json:"id"`
		Type string `json:"type"`
		Alt  string `json:"alt"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	*e = GenuiElement{ID: head.ID, Type: head.Type, Alt: head.Alt, Raw: append(json.RawMessage(nil), data...)}
	return nil
}

func (e GenuiElement) MarshalJSON() ([]byte, error) {
	if len(e.Raw) == 0 {
		return []byte("null"), nil
	}
	return e.Raw, nil
}

type GenuiSurface struct {
	Version     int            `json:"version"`
	Title       string         `json:"title,omitempty"`
	Question    string         `json:"question,omitempty"`
	SubmitLabel string         `json:"submitLabel,omitempty"`
	Elements    []GenuiElement `json:"elements"`
}

type GenuiMediaSource struct {
	Kind     string `json:"kind"`
	Path     string `json:"path,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

type GenuiValue struct {
	Kind     string   `json:"kind"`
	Selected []string `json:"selected,omitempty"`
	Text     string   `json:"text,omitempty"`
}

type GenuiOutcome struct {
	Status string                `json:"status"`
	Values map[string]GenuiValue `json:"values,omitzero"`
	Text   string                `json:"text"`
}

type GenuiDetails struct {
	Redraw  bool          `json:"redraw,omitempty"`
	Genui   *GenuiSurface `json:"genui,omitempty"`
	Outcome *GenuiOutcome `json:"outcome,omitempty"`
}
