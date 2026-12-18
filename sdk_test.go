package sdk

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHMACVerification(t *testing.T) {
	now := time.Unix(1734500000, 0)
	ts := strconv.FormatInt(now.Unix(), 10)
	body := []byte(`{"pluginKey":"demo","config":{"signingSecret":"top-secret"}}`)
	sig := SignRequest("top-secret", ts, body)

	h := http.Header{}
	h.Set(HeaderTimestamp, ts)
	h.Set(HeaderSignature, sig)
	if err := VerifyRequestSignature("top-secret", h, body, now.Add(30*time.Second), DefaultSignatureWindow); err != nil {
		t.Fatalf("合法签名校验失败：%v", err)
	}

	if err := VerifyRequestSignature("top-secret", h, body, now.Add(10*time.Minute), DefaultSignatureWindow); err != ErrInvalidTimestamp {
		t.Fatalf("超时签名应返回 ErrInvalidTimestamp，实际：%v", err)
	}

	hBad := http.Header{}
	hBad.Set(HeaderTimestamp, ts)
	hBad.Set(HeaderSignature, "sha256=deadbeef")
	if err := VerifyRequestSignature("top-secret", hBad, body, now, DefaultSignatureWindow); err != ErrSignatureMismatch {
		t.Fatalf("错签应返回 ErrSignatureMismatch，实际：%v", err)
	}
}

func TestServerRoutesAndSignedRequest(t *testing.T) {
	srv := NewServer(Manifest{
		Key:         "demo_sync",
		DisplayName: "示例同步插件",
		Version:     "0.1.0",
		Traits:      []string{"entity_panel", "scheduled_job"},
	})
	fixedNow := time.Unix(1734500000, 0)
	srv.Now = func() time.Time { return fixedNow }
	srv.OnHealth = func(_ context.Context, req HealthRequest) (*HealthResponse, error) {
		return &HealthResponse{
			OK:      true,
			Message: "connected to " + req.Workspace,
			SyncSchema: &ExternalSyncSchema{
				BoardType: "scrum",
				SourceTypes: []ExternalSyncSourceType{
					{ID: "Story", Name: "Story", Kind: "issue"},
				},
			},
		}, nil
	}
	srv.OnScheduledJob = func(_ context.Context, req ScheduledJobRequest) (*ScheduledJobResult, error) {
		return &ScheduledJobResult{
			OK:      true,
			Summary: "synced " + req.JobKey,
			EntityUpserts: []EntityUpsertSpec{
				{ExternalID: "ENG-1", ResourceType: "demo_issue", EntityTypeKey: "requirement", Title: "Demo", SyncHash: ComputeSyncHash("ENG-1")},
			},
		}, nil
	}

	h := srv.Handler()

	// GET /manifest.json
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/manifest.json", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"demo_sync"`) {
		t.Fatalf("manifest 响应异常：code=%d body=%s", rec.Code, rec.Body.String())
	}

	// GET /health
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"0.1.0"`) {
		t.Fatalf("GET /health 响应异常：code=%d body=%s", rec.Code, rec.Body.String())
	}

	// POST /health 带签名校验
	payload, _ := json.Marshal(HealthRequest{
		PluginKey: "demo_sync",
		Workspace: "rd_default",
		Config:    ConfigMap{"signingSecret": "sec123"},
	})
	reqUnauthorized := httptest.NewRequest(http.MethodPost, "/health", bytes.NewReader(payload))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqUnauthorized)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("缺签请求应返回 401，实际 %d", rec.Code)
	}

	ts := strconv.FormatInt(fixedNow.Unix(), 10)
	reqOK := httptest.NewRequest(http.MethodPost, "/health", bytes.NewReader(payload))
	reqOK.Header.Set(HeaderTimestamp, ts)
	reqOK.Header.Set(HeaderSignature, SignRequest("sec123", ts, payload))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqOK)
	if rec.Code != http.StatusOK {
		t.Fatalf("合法 POST /health 失败：code=%d body=%s", rec.Code, rec.Body.String())
	}
	var healthOut HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &healthOut); err != nil || !healthOut.OK || healthOut.SyncSchema == nil || healthOut.SyncSchema.BoardType != "scrum" {
		t.Fatalf("HealthResponse 解析异常：%+v err=%v", healthOut, err)
	}

	// POST /scheduled-job 返回 entityUpserts
	jobPayload, _ := json.Marshal(ScheduledJobRequest{PluginKey: "demo_sync", JobKey: "sync_loop"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/scheduled-job", bytes.NewReader(jobPayload)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ENG-1"`) {
		t.Fatalf("scheduled-job 响应异常：code=%d body=%s", rec.Code, rec.Body.String())
	}

	// POST /mcp-tool 兼容宿主标准 arguments 键并自动对齐至 Args
	srv.OnMCPTool = func(_ context.Context, req MCPToolRequest) (*MCPToolResult, error) {
		key, _ := req.Args["issueKey"].(string)
		return &MCPToolResult{OK: true, Text: "got:" + key}, nil
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp-tool", strings.NewReader(`{"pluginKey":"demo_sync","toolName":"get_issue","arguments":{"issueKey":"SAM1-10"}}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"got:SAM1-10"`) {
		t.Fatalf("mcp-tool arguments 对齐异常：code=%d body=%s", rec.Code, rec.Body.String())
	}

	// POST /page 宿主标准独立页面路由
	srv.OnWorkspacePage = func(_ context.Context, req WorkspacePageRequest) (*WorkspacePageContent, error) {
		return &WorkspacePageContent{PageKey: req.PageKey, Title: "Dashboard"}, nil
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/page", strings.NewReader(`{"pluginKey":"demo_sync","pageKey":"overview"}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Dashboard"`) {
		t.Fatalf("/page 路由响应异常：code=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestMaskSensitiveAndEntityMappingConfig(t *testing.T) {
	masked := MaskSensitiveText("Authorization: Bearer abcdef1234567890 password=mySuperSecret123 ghp_1234567890123456789012")
	if strings.Contains(masked, "abcdef1234567890") || strings.Contains(masked, "mySuperSecret123") || strings.Contains(masked, "ghp_") {
		t.Fatalf("敏感凭据脱敏不彻底：%s", masked)
	}

	cfg := ParseEntityMappingConfig(`{"typeMap":{"$sprint":"entity:sprint","Story":"entity:requirement"},"priorityMap":{"Highest":"P0"}}`)
	if cfg.TypeMap["$sprint"] != "entity:sprint" || !cfg.ShouldRebuildHierarchy() {
		t.Fatalf("ParseEntityMappingConfig 异常：%+v", cfg)
	}

	if got := TruncateRunes("你好世界测试", 4); got != "你好世界…" {
		t.Fatalf("TruncateRunes 异常：%s", got)
	}
}
