package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func reloadProvidersQuiet(st *State, hub *session.Hub, selectID string) {
	if hub.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var resp gateway.ProviderListPayload
		err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/providers", nil, &resp)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-load", "error", err.Error(), "")
				return
			}
			st.Providers = resp.Providers
			st.DefaultModel = resp.DefaultModel
			st.CompactionDefaults = resp.CompactionDefaults
			if selectID != "" {
				st.ProvidersUI.SelectedID.Set(selectID)
			}
			st.ProvidersUI.SyncSelection(resp.Providers)
			st.bumpData()
		})
	}()
}

func refreshProviderCatalog(st *State, hub *session.Hub) {
	if hub.Client == nil || st.ProvidersUI.RefreshingModels {
		return
	}
	st.ProvidersUI.RefreshingModels = true
	st.bumpData()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var resp gateway.ProviderListPayload
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/refresh", nil, &resp)
		hub.RunUI(func() {
			st.ProvidersUI.RefreshingModels = false
			if err != nil {
				st.Toast("settings-provider-refresh", "error", err.Error(), "")
				st.bumpData()
				return
			}
			st.Providers = resp.Providers
			st.DefaultModel = resp.DefaultModel
			st.CompactionDefaults = resp.CompactionDefaults
			st.ProvidersUI.SyncSelection(resp.Providers)
			st.bumpData()
		})
	}()
}

func testProviderConnection(st *State, hub *session.Hub, providerID, modelID, modelName string) {
	if hub.Client == nil {
		return
	}
	if modelID == "" {
		st.ProvidersUI.TestingProvider[providerID] = true
	} else {
		st.ProvidersUI.TestingModels[providerID+"/"+modelID] = true
	}
	st.bumpData()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		body := map[string]string{"providerId": providerID}
		if modelID != "" {
			body["modelId"] = modelID
		}
		var res gateway.ProviderTestPayload
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/test", body, &res)
		hub.RunUI(func() {
			if modelID == "" {
				delete(st.ProvidersUI.TestingProvider, providerID)
			} else {
				delete(st.ProvidersUI.TestingModels, providerID+"/"+modelID)
			}
			toastID := "settings-provider-test:" + providerID
			if modelID != "" {
				toastID += ":" + modelID
			}
			if err != nil {
				st.Toast(toastID, "error", locales.ProviderTestFailed(err.Error()), "")
			} else if res.OK {
				if modelID != "" {
					label := modelName
					if label == "" {
						label = modelID
					}
					st.Toast(toastID, "success", locales.ProviderTestModelOk(label, res.LatencyMs), "")
				} else {
					st.Toast(toastID, "success", locales.ProviderTestOK(res.LatencyMs), "")
				}
			} else {
				msg := res.Message
				if msg == "" {
					msg = "unknown error"
				}
				if modelID != "" && modelName != "" {
					msg = modelName + " · " + msg
				}
				st.Toast(toastID, "error", locales.ProviderTestFailed(msg), "")
			}
			st.bumpData()
		})
	}()
}

func cancelProviderLogin(st *State, hub *session.Hub) {
	login := st.ProvidersUI.Login
	if login.Cancel != nil {
		login.Cancel()
		login.Cancel = nil
	}
	if login.LoginID != "" && hub != nil && hub.Client != nil {
		lid := login.LoginID
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/login/"+url.PathEscape(lid)+"/cancel", nil, nil)
		}()
	}
	login.LoginID = ""
	login.Starting = false
}

func resetProviderLogin(st *State, hub *session.Hub) {
	cancelProviderLogin(st, hub)
	login := st.ProvidersUI.Login
	login.ProviderID = ""
	login.Kind = ""
	login.Phase = "idle"
	login.Seq = 0
	login.Prompt = nil
	login.Links = nil
	login.DeviceCodes = nil
	login.Instruction = ""
	login.Progress = ""
	login.Error = ""
	login.Answered = false
	login.PromptInput.Set("")
	st.ProvidersUI.bumpLogin()
}

func startProviderLogin(st *State, hub *session.Hub, act Actions, providerID, kind, apiKey string) {
	if hub.Client == nil {
		return
	}
	cancelProviderLogin(st, hub)
	login := st.ProvidersUI.Login
	login.ProviderID = providerID
	login.Kind = kind
	login.Phase = "running"
	login.Seq = 0
	login.Prompt = nil
	login.Links = nil
	login.DeviceCodes = nil
	login.Instruction = ""
	login.Progress = ""
	login.Error = ""
	login.Starting = true
	login.Answered = false
	login.PromptInput.Set("")
	ctx, cancel := context.WithCancel(context.Background())
	login.Cancel = cancel
	st.ProvidersUI.bumpLogin()

	go func() {
		var started struct {
			LoginID string `json:"loginId"`
		}
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/login", map[string]string{
			"providerId": providerID,
			"type":       kind,
		}, &started)
		if err != nil {
			hub.RunUI(func() {
				if ctx.Err() != nil {
					return
				}
				login.Starting = false
				login.Phase = "error"
				login.Error = err.Error()
				st.Toast("settings-provider-login", "error", err.Error(), "")
				st.ProvidersUI.bumpLogin()
			})
			return
		}
		hub.RunUI(func() {
			login.LoginID = started.LoginID
			login.Starting = false
			st.ProvidersUI.bumpLogin()
		})
		streamPath := "/api/v1/platform/providers/login/" + url.PathEscape(started.LoginID) + "/events?after=0"
		streamErr := hub.Client.StreamSSE(ctx, streamPath, func(_, data string) {
			var ev gateway.LoginEvent
			if json.Unmarshal([]byte(data), &ev) != nil {
				return
			}
			hub.RunUI(func() {
				if ctx.Err() != nil || ev.Seq <= login.Seq {
					return
				}
				applyLoginEvent(st, hub, act, started.LoginID, apiKey, ev)
			})
		})
		hub.RunUI(func() {
			if ctx.Err() != nil {
				return
			}
			login.Starting = false
			if login.Phase == "running" {
				login.Phase = "error"
				login.Prompt = nil
				login.Progress = ""
				if streamErr != nil {
					login.Error = streamErr.Error()
				} else {
					login.Error = locales.ProviderLoginInterrupted()
				}
				st.ProvidersUI.bumpLogin()
			}
		})
	}()
}

func applyLoginEvent(st *State, hub *session.Hub, act Actions, loginID, apiKey string, ev gateway.LoginEvent) {
	login := st.ProvidersUI.Login
	login.Seq = ev.Seq
	switch ev.Type {
	case "prompt":
		login.Prompt = ev.Prompt
		if ev.Prompt != nil && ev.Prompt.Type == "select" && len(ev.Prompt.Options) > 0 {
			login.PromptInput.Set(ev.Prompt.Options[0].ID)
		} else {
			login.PromptInput.Set("")
		}
		if apiKey != "" && !login.Answered {
			login.Answered = true
			respondProviderLogin(st, hub, apiKey)
		}
	case "auth_url":
		if ev.URL != "" && !slices.Contains(login.Links, ev.URL) {
			login.Links = append(login.Links, ev.URL)
			if act.OpenExternal != nil {
				act.OpenExternal(ev.URL)
			}
		}
		if ev.Instructions != "" {
			login.Instruction = ev.Instructions
		}
	case "device_code":
		exists := false
		for _, dc := range login.DeviceCodes {
			if dc.UserCode == ev.UserCode && dc.VerificationURI == ev.VerificationURI {
				exists = true
				break
			}
		}
		if !exists {
			login.DeviceCodes = append(login.DeviceCodes, LoginDeviceCode{
				UserCode:        ev.UserCode,
				VerificationURI: ev.VerificationURI,
			})
			if ev.VerificationURI != "" && act.OpenExternal != nil {
				act.OpenExternal(ev.VerificationURI)
			}
		}
	case "info":
		login.Instruction = ev.Message
	case "progress":
		login.Progress = ev.Message
	case "done":
		pid := login.ProviderID
		if login.Cancel != nil {
			login.Cancel()
			login.Cancel = nil
		}
		login.LoginID = ""
		login.Phase = "idle"
		login.Prompt = nil
		st.ProvidersUI.EditingKey.Set(false)
		st.ProvidersUI.APIKeyDraft.Set("")
		st.Toast("settings-provider-login", "success", locales.ProviderAuthorized(), "")
		st.ProvidersUI.bumpLogin()
		reloadProvidersQuiet(st, hub, pid)
		return
	case "error":
		if login.Cancel != nil {
			login.Cancel()
			login.Cancel = nil
		}
		login.LoginID = ""
		login.Phase = "error"
		login.Prompt = nil
		login.Error = ev.Message
		st.Toast("settings-provider-login", "error", ev.Message, "")
	}
	st.ProvidersUI.bumpLogin()
}

func respondProviderLogin(st *State, hub *session.Hub, value string) {
	login := st.ProvidersUI.Login
	lid := login.LoginID
	if hub.Client == nil || lid == "" {
		return
	}
	login.Prompt = nil
	login.PromptInput.Set("")
	st.ProvidersUI.bumpLogin()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/login/"+url.PathEscape(lid)+"/responses", map[string]string{
			"value": value,
		}, nil)
		if err != nil {
			hub.RunUI(func() {
				login.Phase = "error"
				login.Error = err.Error()
				st.Toast("settings-provider-login", "error", err.Error(), "")
				st.ProvidersUI.bumpLogin()
			})
		}
	}()
}

func copyProviderKey(st *State, hub *session.Hub, act Actions, providerID string) {
	if hub.Client == nil || act.CopyText == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp struct {
			Key string `json:"key"`
		}
		err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/providers/"+url.PathEscape(providerID)+"/key", nil, &resp)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-provider-copy", "error", err.Error(), "")
				return
			}
			act.CopyText(resp.Key)
			st.Toast("settings-provider-copy", "success", locales.ProviderKeyCopied(), "")
		})
	}()
}

func logoutProvider(st *State, hub *session.Hub, providerID, name string) {
	if hub.Client == nil {
		return
	}
	resetProviderLogin(st, hub)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/logout", map[string]string{
			"providerId": providerID,
		}, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-provider-logout", "error", err.Error(), "")
				return
			}
			st.Toast("settings-provider-logout", "success", locales.ProviderLoggedOut(name), "")
			reloadProvidersQuiet(st, hub, providerID)
		})
	}()
}

func saveCustomProvider(st *State, hub *session.Hub) {
	d := st.ProvidersUI.CustomDraft
	if d == nil || hub.Client == nil || d.Saving {
		return
	}
	id, payload, errMsg := buildCustomProviderPayload(d)
	if errMsg != "" {
		d.ErrorText = errMsg
		st.ProvidersUI.bumpCustom()
		return
	}
	d.ErrorText = ""
	d.Saving = true
	st.ProvidersUI.bumpCustom()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/providers/custom/"+url.PathEscape(id), payload, nil)
		hub.RunUI(func() {
			d.Saving = false
			if err != nil {
				d.ErrorText = err.Error()
				st.Toast("settings-provider-custom", "error", err.Error(), "")
				st.ProvidersUI.bumpCustom()
				return
			}
			st.ProvidersUI.Creating.Set(false)
			st.ProvidersUI.EditingID.Set("")
			st.ProvidersUI.CustomDraft = nil
			st.Toast("settings-provider-custom", "success", locales.ProviderSaved(), "")
			reloadProvidersQuiet(st, hub, id)
		})
	}()
}

func deleteCustomProvider(st *State, hub *session.Hub, providerID string) {
	if hub.Client == nil || providerID == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodDelete, "/api/v1/platform/providers/custom/"+url.PathEscape(providerID), nil, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-provider-custom", "error", err.Error(), "")
				return
			}
			st.ProvidersUI.Creating.Set(false)
			st.ProvidersUI.EditingID.Set("")
			st.ProvidersUI.CustomDraft = nil
			st.ProvidersUI.SelectedID.Set("")
			st.Toast("settings-provider-custom", "success", locales.ProviderDeleted(), "")
			reloadProvidersQuiet(st, hub, "")
		})
	}()
}

func saveModelParams(st *State, hub *session.Hub, reasoning bool) {
	d := st.ProvidersUI.ParamsDraft
	if d == nil || hub.Client == nil || d.Saving {
		return
	}
	patch, ok := buildModelParamsPatch(d, reasoning)
	if !ok {
		st.Toast("settings-model-params", "error", locales.ProviderInvalidNumbers(), "")
		return
	}
	d.Saving = true
	st.ProvidersUI.bumpParams()
	pid, mid := d.ProviderID, d.ModelID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		path := fmt.Sprintf("/api/v1/platform/providers/%s/models/%s/params", url.PathEscape(pid), url.PathEscape(mid))
		err := hub.Client.DoJSON(ctx, http.MethodPut, path, patch, nil)
		hub.RunUI(func() {
			d.Saving = false
			if err != nil {
				st.Toast("settings-model-params", "error", err.Error(), "")
				st.ProvidersUI.bumpParams()
				return
			}
			st.Toast("settings-model-params", "success", locales.SettingsSaved(), "")
			st.ProvidersUI.bumpParams()
			reloadProvidersQuiet(st, hub, pid)
		})
	}()
}

func resetModelParams(st *State, hub *session.Hub, pid, mid string) {
	if hub.Client == nil || pid == "" || mid == "" {
		return
	}
	d := st.ProvidersUI.ParamsDraft
	if d != nil {
		if d.Saving {
			return
		}
		d.Saving = true
		st.ProvidersUI.bumpParams()
	}
	patch := map[string]any{
		"maxTokens": nil, "contextWindow": nil,
		"compactionReserveTokens": nil, "compactionKeepRecentTokens": nil,
		"thinkingLevel": nil, "samplingParams": nil,
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		path := fmt.Sprintf("/api/v1/platform/providers/%s/models/%s/params", url.PathEscape(pid), url.PathEscape(mid))
		err := hub.Client.DoJSON(ctx, http.MethodPut, path, patch, nil)
		hub.RunUI(func() {
			if d != nil {
				d.Saving = false
			}
			if err != nil {
				st.Toast("settings-model-params", "error", err.Error(), "")
				st.ProvidersUI.bumpParams()
				return
			}
			st.ProvidersUI.ExpandedModelID.Set("")
			st.ProvidersUI.ParamsDraft = nil
			st.Toast("settings-model-params", "success", locales.SettingsSaved(), "")
			st.ProvidersUI.bumpParams()
			reloadProvidersQuiet(st, hub, pid)
		})
	}()
}

func setAllModelsEnabled(st *State, hub *session.Hub, prov gateway.ProviderItem, enabled bool) {
	if hub.Client == nil || st.ProvidersUI.BulkUpdating.Peek() {
		return
	}
	var targets []string
	for _, m := range prov.Models {
		if m.Enabled != enabled {
			targets = append(targets, m.ID)
		}
	}
	if len(targets) == 0 {
		return
	}
	st.ProvidersUI.BulkUpdating.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		var lastErr error
		for _, mid := range targets {
			path := fmt.Sprintf("/api/v1/platform/providers/%s/models/%s/enabled", url.PathEscape(prov.ID), url.PathEscape(mid))
			if err := hub.Client.DoJSON(ctx, http.MethodPut, path, map[string]bool{"enabled": enabled}, nil); err != nil {
				lastErr = err
				break
			}
		}
		hub.RunUI(func() {
			st.ProvidersUI.BulkUpdating.Set(false)
			if lastErr != nil {
				st.Toast("settings-model-en", "error", lastErr.Error(), "")
			} else {
				st.Toast("settings-model-en", "success", locales.SettingsSaved(), "")
			}
			reloadProvidersQuiet(st, hub, prov.ID)
		})
	}()
}

func setDefaultModel(st *State, hub *session.Hub, patch map[string]string) {
	if hub.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp struct {
			DefaultModel *gateway.DefaultModelView `json:"defaultModel"`
		}
		err := hub.Client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/providers/default-model", patch, &resp)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-default-model", "error", err.Error(), "")
				st.bumpData()
				return
			}
			st.DefaultModel = resp.DefaultModel
			st.Toast("settings-default-model", "success", locales.SettingsSaved(), "")
			st.bumpData()
		})
	}()
}

func setModelEnabled(st *State, hub *session.Hub, pid, mid string, enabled bool) {
	if hub.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		path := fmt.Sprintf("/api/v1/platform/providers/%s/models/%s/enabled", url.PathEscape(pid), url.PathEscape(mid))
		err := hub.Client.DoJSON(ctx, http.MethodPut, path, map[string]bool{"enabled": enabled}, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-model-en", "error", err.Error(), "")
			} else {
				st.Toast("settings-model-en", "success", locales.SettingsSaved(), "")
			}
			reloadProvidersQuiet(st, hub, pid)
		})
	}()
}
