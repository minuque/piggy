package session

import (
	"cmp"
	"encoding/json"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

type GeneratedImage struct {
	Path     string `json:"path"`
	MimeType string `json:"mimeType"`
}

type ModelToolSubject struct {
	Type         string           `json:"type"`
	Query        string           `json:"query"`
	Provider     string           `json:"provider"`
	Model        string           `json:"model"`
	StopReason   string           `json:"stopReason"`
	ErrorMessage string           `json:"errorMessage"`
	Count        *int             `json:"count"`
	Images       []GeneratedImage `json:"images"`
}

type modelToolInput struct {
	Type      string                     `json:"type"`
	Query     string                     `json:"query"`
	Provider  string                     `json:"provider"`
	Model     string                     `json:"model"`
	Prompt    string                     `json:"prompt"`
	Questions map[string]json.RawMessage `json:"questions"`
}

var modelToolVerbs = map[string][2]func() string{
	"model_list":      {locales.ToolModelListed, locales.ToolModelListing},
	"generate_images": {locales.ToolImagesGenerated, locales.ToolImagesGenerating},
	"classify":        {locales.ToolClassified, locales.ToolClassifying},
}

func modelToolInputOf(entry *ToolCallEntry) modelToolInput {
	var in modelToolInput
	_ = json.Unmarshal(entry.Input, &in)
	return in
}

func ModelToolOf(entry *ToolCallEntry) (ModelToolSubject, bool) {
	if _, ok := modelToolVerbs[entry.ToolName]; !ok {
		return ModelToolSubject{}, false
	}
	var details struct {
		Subject ModelToolSubject `json:"subject"`
	}
	_ = json.Unmarshal(entry.Details, &details)
	subject, in := details.Subject, modelToolInputOf(entry)
	subject.Type = cmp.Or(subject.Type, in.Type)
	subject.Query = cmp.Or(subject.Query, in.Query)
	subject.Provider = cmp.Or(subject.Provider, in.Provider)
	subject.Model = cmp.Or(subject.Model, in.Model)
	if count := len(in.Questions); subject.Count == nil && count > 0 {
		subject.Count = &count
	}
	return subject, true
}

func ModelToolInputText(entry *ToolCallEntry) string {
	switch entry.ToolName {
	case "generate_images":
		return strings.TrimSpace(modelToolInputOf(entry).Prompt)
	case "classify":
		return string(entry.Input)
	}
	return ""
}

func (e *ToolCallEntry) ImageTotal() int {
	return max(len(e.Images), len(e.ImageFiles))
}

func describeModelTool(entry *ToolCallEntry) *ToolCallEntry {
	subject, ok := ModelToolOf(entry)
	if !ok {
		return entry
	}
	verbs := modelToolVerbs[entry.ToolName]
	entry.Verb, entry.LiveVerb = verbs[0](), verbs[1]()
	failed := subject.StopReason != "" && subject.StopReason != "stop"
	var parts []string
	add := func(part string) {
		if part != "" {
			parts = append(parts, part)
		}
	}
	switch entry.ToolName {
	case "model_list":
		switch subject.Type {
		case "image":
			add(locales.ModelKindImage())
		case "classifier":
			add(locales.ModelKindClassifier())
		}
		add(subject.Query)
		if subject.Count != nil {
			add(locales.ModelCount(*subject.Count))
		}
	case "generate_images":
		add(subject.Model)
		for _, image := range subject.Images {
			if image.Path != "" {
				entry.ImageFiles = append(entry.ImageFiles, image.Path)
			}
		}
		if n := len(entry.ImageFiles); n > 0 {
			add(locales.EventImages(n))
		}
		if failed {
			entry.Verb = locales.ToolImagesNotGenerated()
		}
	case "classify":
		add(subject.Model)
		if subject.Count != nil {
			add(locales.ClassifyQuestionCount(*subject.Count))
		}
		if failed {
			entry.Verb = locales.ToolNotClassified()
		}
	}
	if failed {
		entry.IsError = true
		add(FirstLine(subject.ErrorMessage))
	}
	entry.Target = strings.Join(parts, " · ")
	return entry
}
