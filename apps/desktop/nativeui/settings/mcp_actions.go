package settings

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func probeMcpScope(st *State, hub *session.Hub, notify bool) {
	if hub.Client == nil || st.McpUI.Probing.Peek() {
		return
	}
	scope := st.Scope(hub)
	st.McpUI.Probing.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var resp gateway.McpProbePayload
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/mcp/probe", map[string]string{"scope": scope}, &resp)
		hub.RunUI(func() {
			st.McpUI.Probing.Set(false)
			if err != nil {
				st.Toast("settings-mcp-probe", "error", err.Error(), "")
				return
			}
			if resp.Probes != nil {
				st.McpProbes = resp.Probes
			}
			if notify {
				st.Toast("settings-mcp-probe", "success", locales.McpProbeDone(), resp.Note)
			}
			st.bumpData()
		})
	}()
}

func saveMcpEntries(st *State, hub *session.Hub, entries []parsedMcpEntry, previousName string, overwrite bool) {
	if hub.Client == nil || len(entries) == 0 || st.McpUI.Saving.Peek() {
		return
	}
	scope := st.Scope(hub)
	st.McpUI.Saving.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var lastName string
		for i, entry := range entries {
			body := map[string]any{
				"scope":     scope,
				"name":      entry.Name,
				"config":    entry.Config,
				"overwrite": overwrite,
			}
			if i == 0 && previousName != "" {
				body["previousName"] = previousName
			}
			var res struct {
				OK    bool   `json:"ok"`
				Error string `json:"error"`
			}
			if err := hub.Client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/mcp/server", body, &res); err != nil {
				hub.RunUI(func() {
					st.McpUI.Saving.Set(false)
					st.Toast("settings-mcp", "error", err.Error(), "")
				})
				return
			}
			if !res.OK {
				msg := res.Error
				if msg == "" {
					msg = "failed to save MCP server"
				}
				hub.RunUI(func() {
					st.McpUI.Saving.Set(false)
					st.Toast("settings-mcp", "error", msg, "")
				})
				return
			}
			lastName = entry.Name
		}
		hub.RunUI(func() {
			st.McpUI.Saving.Set(false)
			st.McpUI.Creating.Set(false)
			if lastName != "" {
				st.McpUI.SelectedName.Set(lastName)
				st.McpUI.SelectedKind.Set("own")
			}
			if len(entries) > 1 {
				st.Toast("settings-mcp", "success", locales.McpImportedCount(len(entries)), "")
			} else {
				st.Toast("settings-mcp", "success", locales.SettingsSaved(), "")
			}
			st.loadTab(hub, tabMcp, true)
		})
	}()
}

func patchMcp(st *State, hub *session.Hub, scope string, body map[string]any, toastMsg string) {
	if hub.Client == nil {
		return
	}
	body["scope"] = scope
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/mcp/server", body, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-mcp", "error", err.Error(), "")
			} else {
				msg := toastMsg
				if msg == "" {
					msg = locales.SettingsSaved()
				}
				st.Toast("settings-mcp", "success", msg, "")
			}
			st.loadTab(hub, tabMcp, true)
		})
	}()
}

func deleteMcpServer(st *State, hub *session.Hub, name string) {
	if hub.Client == nil || name == "" {
		return
	}
	scope := st.Scope(hub)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodDelete, "/api/v1/platform/mcp/server", map[string]string{
			"scope": scope,
			"name":  name,
		}, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-mcp", "error", err.Error(), "")
				return
			}
			if st.McpUI.SelectedName.Peek() == name {
				st.McpUI.SelectedName.Set("")
				st.McpUI.SelectedKind.Set("")
			}
			st.Toast("settings-mcp", "success", locales.McpDeleted(name), "")
			st.loadTab(hub, tabMcp, true)
		})
	}()
}

func resetMcpLogin(st *State, hub *session.Hub) {
	mui := st.McpUI
	if mui == nil {
		return
	}
	loginID := mui.Login.LoginID
	if mui.Login.cancel != nil {
		mui.Login.cancel()
		mui.Login.cancel = nil
	}
	if loginID != "" && hub != nil && hub.Client != nil {
		go func(id string) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/mcp/login/"+url.PathEscape(id)+"/cancel", nil, nil)
		}(loginID)
	}
	mui.Login = McpLoginState{Phase: "idle"}
	mui.bumpLogin()
}

func startMcpLogin(st *State, hub *session.Hub, act Actions, name string) {
	if hub.Client == nil || name == "" {
		return
	}
	resetMcpLogin(st, hub)
	mui := st.McpUI
	scope := st.Scope(hub)
	ctx, cancel := context.WithCancel(context.Background())
	mui.Login = McpLoginState{
		Phase:      "running",
		ServerName: name,
		StatusText: locales.ProviderWaitingAuth(),
		cancel:     cancel,
	}
	mui.bumpLogin()

	go func() {
		var resp struct {
			LoginID string `json:"loginId"`
		}
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/mcp/login", map[string]string{
			"scope": scope,
			"name":  name,
		}, &resp)
		if err != nil || resp.LoginID == "" {
			hub.RunUI(func() {
				if mui.Login.ServerName != name {
					return
				}
				msg := locales.ProviderLoginInterrupted()
				if err != nil {
					msg = err.Error()
				}
				mui.Login.Phase = "error"
				mui.Login.Error = msg
				mui.Login.cancel = nil
				mui.bumpLogin()
				st.Toast("settings-mcp-auth", "error", msg, "")
			})
			return
		}
		hub.RunUI(func() {
			if mui.Login.ServerName == name {
				mui.Login.LoginID = resp.LoginID
				mui.bumpLogin()
			}
		})
		streamPath := "/api/v1/platform/mcp/login/" + url.PathEscape(resp.LoginID) + "/events"
		var finished bool
		streamErr := hub.Client.StreamSSE(ctx, streamPath, func(_, data string) {
			var ev gateway.LoginEvent
			if json.Unmarshal([]byte(data), &ev) != nil {
				return
			}
			hub.RunUI(func() {
				if mui.Login.LoginID != resp.LoginID {
					return
				}
				switch ev.Type {
				case "info", "progress":
					mui.Login.StatusText = ev.Message
				case "auth_url":
					mui.Login.AuthURL = ev.URL
					mui.Login.Instructions = ev.Instructions
					if act.OpenExternal != nil && ev.URL != "" {
						act.OpenExternal(ev.URL)
					}
				case "device_code":
					mui.Login.DeviceCode = ev.UserCode
					mui.Login.VerificationURI = ev.VerificationURI
				case "done":
					finished = true
					mui.Login = McpLoginState{Phase: "idle"}
					st.Toast("settings-mcp-auth", "success", locales.ProviderAuthorized(), name)
					probeMcpScope(st, hub, false)
				case "error":
					finished = true
					mui.Login.Phase = "error"
					mui.Login.Error = ev.Message
					mui.Login.cancel = nil
					st.Toast("settings-mcp-auth", "error", ev.Message, "")
				}
				mui.bumpLogin()
			})
		})
		if !finished && ctx.Err() == nil {
			hub.RunUI(func() {
				if mui.Login.LoginID != resp.LoginID {
					return
				}
				msg := locales.ProviderLoginInterrupted()
				if streamErr != nil {
					msg = streamErr.Error()
				}
				mui.Login.Phase = "error"
				mui.Login.Error = msg
				mui.Login.cancel = nil
				mui.bumpLogin()
			})
		}
	}()
}

func logoutMcpServer(st *State, hub *session.Hub, name string) {
	if hub.Client == nil || name == "" {
		return
	}
	scope := st.Scope(hub)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/mcp/logout", map[string]string{
			"scope": scope,
			"name":  name,
		}, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-mcp-auth", "error", err.Error(), "")
				return
			}
			st.Toast("settings-mcp-auth", "success", locales.McpLoggedOut(name), "")
			probeMcpScope(st, hub, false)
		})
	}()
}
