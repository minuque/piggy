package gateway

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type HTTPError struct {
	Status int
	Path   string
	Body   string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("gateway http %d on %s: %s", e.Status, e.Path, e.Body)
}

func httpError(resp *http.Response, path string, limit int64) error {
	msgBytes, _ := io.ReadAll(io.LimitReader(resp.Body, limit))
	return &HTTPError{Status: resp.StatusCode, Path: path, Body: strings.TrimSpace(string(msgBytes))}
}

func (c *WSGatewayClient) DoJSON(ctx context.Context, method, path string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.origin+path, bodyReader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return httpError(resp, path, 2048)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *WSGatewayClient) StreamSSE(ctx context.Context, path string, onEvent func(eventType, data string)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.origin+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	streamClient := &http.Client{Transport: c.httpClient.Transport}
	resp, err := streamClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return httpError(resp, path, 2048)
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 16*1024), 256*1024)
	var eventType string
	var dataLines []string
	flush := func() {
		if len(dataLines) == 0 {
			eventType = ""
			return
		}
		ev := eventType
		if ev == "" {
			ev = "message"
		}
		if onEvent != nil {
			onEvent(ev, strings.Join(dataLines, "\n"))
		}
		eventType = ""
		dataLines = dataLines[:0]
	}
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "event:"); ok {
			eventType = strings.TrimSpace(rest)
		} else if rest, ok := strings.CutPrefix(line, "data:"); ok {
			dataLines = append(dataLines, strings.TrimPrefix(rest, " "))
		}
	}
	flush()
	if err := scanner.Err(); err != nil && ctx.Err() == nil {
		return err
	}
	return nil
}

func (c *WSGatewayClient) SessionCards(ctx context.Context) ([]SessionCard, error) {
	var resp SessionCardsResponse
	if err := c.DoJSON(ctx, http.MethodGet, "/api/v1/platform/session-cards", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Cards, nil
}

func (c *WSGatewayClient) SessionArchives(ctx context.Context) (map[string]int64, error) {
	var resp SessionArchivesResponse
	if err := c.DoJSON(ctx, http.MethodGet, "/api/v1/platform/session-archives", nil, &resp); err != nil {
		return nil, err
	}
	if resp.Archives == nil {
		return map[string]int64{}, nil
	}
	return resp.Archives, nil
}

func (c *WSGatewayClient) PatchSessionArchives(ctx context.Context, archive, unarchive []string) (map[string]int64, error) {
	patch := map[string]any{}
	if len(archive) > 0 {
		patch["archive"] = archive
	}
	if len(unarchive) > 0 {
		patch["unarchive"] = unarchive
	}
	return c.patchArchives(ctx, patch)
}

func (c *WSGatewayClient) RearchiveSessions(ctx context.Context, archivedAt map[string]int64) (map[string]int64, error) {
	return c.patchArchives(ctx, map[string]any{"archivedAt": archivedAt})
}

func (c *WSGatewayClient) patchArchives(ctx context.Context, patch map[string]any) (map[string]int64, error) {
	var resp SessionArchivesResponse
	if err := c.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/session-archives", patch, &resp); err != nil {
		return nil, err
	}
	return resp.Archives, nil
}

func (c *WSGatewayClient) RenameSession(ctx context.Context, id, name string) error {
	return c.DoJSON(ctx, http.MethodPost, "/api/v1/platform/rename-session", map[string]string{
		"id":   id,
		"name": name,
	}, nil)
}

func (c *WSGatewayClient) SessionRemoval(ctx context.Context, ids []string) (SessionRemoval, error) {
	var resp SessionRemoval
	err := c.DoJSON(ctx, http.MethodPost, "/api/v1/platform/session-removal", map[string]any{"ids": ids}, &resp)
	return resp, err
}

func (c *WSGatewayClient) DeleteSessions(ctx context.Context, ids []string, discardFiles bool) (*DeleteSessionsResponse, error) {
	var resp DeleteSessionsResponse
	if err := c.DoJSON(ctx, http.MethodPost, "/api/v1/platform/delete-sessions", map[string]any{
		"ids":          ids,
		"discardFiles": discardFiles,
	}, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) ExportSession(ctx context.Context, id, format string) ([]byte, error) {
	path := fmt.Sprintf("/api/v1/platform/sessions/%s/export?format=%s",
		url.PathEscape(id), url.QueryEscape(format))
	data, _, err := c.FetchBytes(ctx, path)
	return data, err
}

func (c *WSGatewayClient) TranscriptPage(ctx context.Context, sessionID, known, after string) (*TranscriptPageResponse, error) {
	var resp TranscriptPageResponse
	q := url.Values{}
	q.Set("sessionId", sessionID)
	if known != "" {
		q.Set("known", known)
	}
	if after != "" {
		q.Set("after", after)
	}
	path := "/api/v1/platform/transcript?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) TranscriptBefore(ctx context.Context, sessionID, before string) (*TranscriptPageResponse, error) {
	var resp TranscriptPageResponse
	q := url.Values{}
	q.Set("sessionId", sessionID)
	q.Set("before", before)
	if err := c.DoJSON(ctx, http.MethodGet, "/api/v1/platform/transcript?"+q.Encode(), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) TranscriptItem(ctx context.Context, sessionID, itemID string) (*TranscriptItem, error) {
	var resp TranscriptItemResponse
	q := url.Values{}
	q.Set("sessionId", sessionID)
	q.Set("id", itemID)
	path := "/api/v1/platform/transcript/item?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Item, nil
}

func (c *WSGatewayClient) FetchBytes(ctx context.Context, path string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.origin+path, nil)
	if err != nil {
		return nil, "", err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, "", httpError(resp, path, 1024)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 20*1024*1024))
	if err != nil {
		return nil, "", err
	}
	return data, resp.Header.Get("Content-Type"), nil
}

func (c *WSGatewayClient) Preferences(ctx context.Context) (*UserPreferences, bool, error) {
	var resp PreferencesResponse
	if err := c.DoJSON(ctx, http.MethodGet, "/api/v1/platform/preferences", nil, &resp); err != nil {
		return nil, false, err
	}
	return &resp.Preferences, resp.Exists, nil
}

func (c *WSGatewayClient) PatchPreferences(ctx context.Context, patch map[string]any) (*UserPreferences, error) {
	var resp PreferencesResponse
	if err := c.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/preferences", patch, &resp); err != nil {
		return nil, err
	}
	return &resp.Preferences, nil
}

func (c *WSGatewayClient) ContextUsage(ctx context.Context, sessionID string) (*ContextUsageEstimate, error) {
	var resp ContextUsageResponse
	path := "/api/v1/platform/context-usage?sessionId=" + url.QueryEscape(sessionID)
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Usage, nil
}

func (c *WSGatewayClient) ContextPreview(ctx context.Context, sessionID string) (*ContextUsagePreview, error) {
	var resp ContextUsageResponse
	path := "/api/v1/platform/context-usage?sessionId=" + url.QueryEscape(sessionID) + "&preview=1"
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Preview, nil
}

func (c *WSGatewayClient) SearchFiles(ctx context.Context, cwd, query string) ([]FileSearchEntry, error) {
	var resp FileSearchResponse
	path := fmt.Sprintf("/api/v1/platform/files?cwd=%s&q=%s", url.QueryEscape(cwd), url.QueryEscape(query))
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Entries, nil
}

func (c *WSGatewayClient) WorkspaceCommands(ctx context.Context, cwd, sessionID string) (*WorkspaceCommandsResponse, error) {
	var resp WorkspaceCommandsResponse
	path := fmt.Sprintf("/api/v1/platform/skills?cwd=%s", url.QueryEscape(cwd))
	if sessionID != "" {
		path += "&sessionId=" + url.QueryEscape(sessionID)
	}
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) StageAttachment(ctx context.Context, batch, name, mimeType string, data []byte) (string, error) {
	path := fmt.Sprintf("/api/v1/platform/attachments/stage?batch=%s&name=%s&mimeType=%s",
		url.QueryEscape(batch), url.QueryEscape(name), url.QueryEscape(mimeType))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.origin+path, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mimeType)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msgBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("stage attachment http %d: %s", resp.StatusCode, strings.TrimSpace(string(msgBytes)))
	}
	var out StageAttachmentResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return out.ID, nil
}

func (c *WSGatewayClient) DiscardAttachments(ctx context.Context, batch string, ids ...string) error {
	body := map[string]any{"batch": batch}
	if len(ids) > 0 {
		body["ids"] = ids
	}
	return c.DoJSON(ctx, http.MethodPost, "/api/v1/platform/attachments/discard", body, nil)
}

func (c *WSGatewayClient) GitDiff(ctx context.Context, cwd string) (*GitDiff, error) {
	return c.GitDiffWithOptions(ctx, cwd, "", "", false)
}

func (c *WSGatewayClient) GitDiffWithOptions(ctx context.Context, cwd, base, commit string, ignoreWS bool) (*GitDiff, error) {
	var resp GitDiffResponse
	q := url.Values{}
	q.Set("cwd", cwd)
	if base != "" {
		q.Set("base", base)
	}
	if commit != "" {
		q.Set("commit", commit)
	}
	if ignoreWS {
		q.Set("ignoreWhitespace", "1")
	}
	path := "/api/v1/platform/git/diff?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Diff, nil
}

func (c *WSGatewayClient) GitCommits(ctx context.Context, cwd string, limit, offset int) (*GitCommitsResponse, error) {
	var resp GitCommitsResponse
	q := url.Values{}
	q.Set("cwd", cwd)
	if limit > 0 {
		q.Set("limit", fmt.Sprintf("%d", limit))
	}
	if offset > 0 {
		q.Set("offset", fmt.Sprintf("%d", offset))
	}
	path := "/api/v1/platform/git/commits?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) GitFileDiff(ctx context.Context, cwd, filePath, base, commit string) (*GitFileDiffResponse, error) {
	var resp GitFileDiffResponse
	q := url.Values{}
	q.Set("cwd", cwd)
	q.Set("path", filePath)
	if base != "" {
		q.Set("base", base)
	}
	if commit != "" {
		q.Set("commit", commit)
	}
	path := "/api/v1/platform/git/file?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) ListDirectory(ctx context.Context, cwd, relPath string) ([]DirectoryEntry, error) {
	var resp DirectoryListResponse
	q := url.Values{}
	q.Set("cwd", cwd)
	if relPath == "" {
		relPath = "."
	}
	q.Set("path", relPath)
	path := "/api/v1/platform/fs/list?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Entries, nil
}

func (c *WSGatewayClient) ReadFileText(ctx context.Context, cwd, relPath string) (*FileTextResponse, error) {
	var resp FileTextResponse
	q := url.Values{}
	q.Set("cwd", cwd)
	q.Set("path", relPath)
	path := "/api/v1/platform/fs/text?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *WSGatewayClient) SearchContent(ctx context.Context, cwd, query string) (*ContentSearchResponse, error) {
	var resp ContentSearchResponse
	q := url.Values{}
	q.Set("cwd", cwd)
	q.Set("q", query)
	path := "/api/v1/platform/fs/search?" + q.Encode()
	if err := c.DoJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
