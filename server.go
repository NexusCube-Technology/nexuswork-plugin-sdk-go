package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const defaultMaxBodyBytes = 4 << 20 // 4 MiB

// Server 面向 NexusWork 远程 HTTP 插件的轻量零依赖协议服务器
type Server struct {
	Manifest     Manifest
	MaxBodyBytes int64
	MaxSkew      time.Duration
	Now          func() time.Time

	OnHealth        func(ctx context.Context, req HealthRequest) (*HealthResponse, error)
	OnResources     func(ctx context.Context, req ResourcesRequest) (*ResourcesResponse, error)
	OnPanel         func(ctx context.Context, req PanelRequest) (*PanelCard, error)
	OnAction        func(ctx context.Context, req ActionRequest) (*ActionResult, error)
	OnGuard         func(ctx context.Context, req GuardRequest) (*GuardCheckResult, error)
	OnPromptContext func(ctx context.Context, req PromptContextRequest) (*PromptContextResponse, error)
	OnMCPTool       func(ctx context.Context, req MCPToolRequest) (*MCPToolResult, error)
	OnEntityHook    func(ctx context.Context, req EntityHookRequest) (*EntityHookResult, error)
	OnScheduledJob  func(ctx context.Context, req ScheduledJobRequest) (*ScheduledJobResult, error)
	OnWebhook       func(ctx context.Context, req WebhookRequest) (*WebhookResult, error)
	OnWorkspacePage func(ctx context.Context, req WorkspacePageRequest) (*WorkspacePageContent, error)
}

// NewServer 创建标准协议路由器实例
func NewServer(manifest Manifest) *Server {
	return &Server{
		Manifest:     manifest,
		MaxBodyBytes: defaultMaxBodyBytes,
		MaxSkew:      DefaultSignatureWindow,
		Now:          time.Now,
	}
}

// Handler 构建符合 NexusWork HTTP Protocol v1.1 的标准 http.Handler
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/manifest.json", s.handleManifest)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/resources", s.handleResources)
	mux.HandleFunc("/panel", s.handlePanel)
	mux.HandleFunc("/action", s.handleAction)
	mux.HandleFunc("/guard", s.handleGuard)
	mux.HandleFunc("/prompt-context", s.handlePromptContext)
	mux.HandleFunc("/mcp-tool", s.handleMCPTool)
	mux.HandleFunc("/entity-hook", s.handleEntityHook)
	mux.HandleFunc("/scheduled-job", s.handleScheduledJob)
	mux.HandleFunc("/webhook", s.handleWebhook)
	mux.HandleFunc("/page", s.handleWorkspacePage)
	mux.HandleFunc("/workspace-page", s.handleWorkspacePage)
	return mux
}

// ListenAndServe 启动 HTTP 服务并监听 SIGINT/SIGTERM 优雅退出
func (s *Server) ListenAndServe(addr string) error {
	if strings.TrimSpace(addr) == "" {
		port := strings.TrimSpace(os.Getenv("PORT"))
		if port == "" {
			port = "8080"
		}
		addr = ":" + port
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-sigCh:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	}
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Server) maxBody() int64 {
	if s.MaxBodyBytes > 0 {
		return s.MaxBodyBytes
	}
	return defaultMaxBodyBytes
}

func (s *Server) readAndVerify(w http.ResponseWriter, r *http.Request, target any, getSecret func() string) bool {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "仅支持 POST 请求"})
		return false
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, s.maxBody()+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "读取请求体失败"})
		return false
	}
	if int64(len(body)) > s.maxBody() {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"ok": false, "error": "请求体超过大小限制"})
		return false
	}
	if err := json.Unmarshal(body, target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": fmt.Sprintf("请求 JSON 解析失败：%v", err)})
		return false
	}
	secret := strings.TrimSpace(getSecret())
	if secret != "" {
		if err := VerifyRequestSignature(secret, r.Header, body, s.now(), s.MaxSkew); err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": err.Error()})
			return false
		}
	}
	return true
}

func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "仅支持 GET 请求"})
		return
	}
	writeJSON(w, http.StatusOK, s.Manifest)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, HealthResponse{
			OK:        true,
			PluginKey: s.Manifest.Key,
			Version:   s.Manifest.Version,
			Message:   s.Manifest.DisplayName + " running",
		})
		return
	}
	var req HealthRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnHealth == nil {
		writeJSON(w, http.StatusOK, HealthResponse{
			OK:        true,
			PluginKey: s.Manifest.Key,
			Version:   s.Manifest.Version,
			Message:   s.Manifest.DisplayName + " 健康检查通过",
		})
		return
	}
	res, err := s.OnHealth(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusOK, HealthResponse{OK: false, PluginKey: s.Manifest.Key, Version: s.Manifest.Version, Message: err.Error()})
		return
	}
	if res.PluginKey == "" {
		res.PluginKey = s.Manifest.Key
	}
	if res.Version == "" {
		res.Version = s.Manifest.Version
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleResources(w http.ResponseWriter, r *http.Request) {
	var req ResourcesRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnResources == nil {
		writeJSON(w, http.StatusOK, ResourcesResponse{Items: []ResourceSearchItem{}})
		return
	}
	res, err := s.OnResources(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if res.Items == nil {
		res.Items = []ResourceSearchItem{}
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handlePanel(w http.ResponseWriter, r *http.Request) {
	var req PanelRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnPanel == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]any{"ok": false, "error": "插件未实现 panel 切面"})
		return
	}
	res, err := s.OnPanel(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAction(w http.ResponseWriter, r *http.Request) {
	var req ActionRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnAction == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]any{"ok": false, "error": "插件未实现 action 切面"})
		return
	}
	res, err := s.OnAction(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ActionResult{OK: false, Message: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleGuard(w http.ResponseWriter, r *http.Request) {
	var req GuardRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnGuard == nil {
		writeJSON(w, http.StatusNotImplemented, GuardCheckResult{Passed: false, Message: "插件未实现 guard 切面"})
		return
	}
	res, err := s.OnGuard(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusOK, GuardCheckResult{Passed: false, Message: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handlePromptContext(w http.ResponseWriter, r *http.Request) {
	var req PromptContextRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnPromptContext == nil {
		writeJSON(w, http.StatusOK, PromptContextResponse{Snippets: []PromptContextSnippet{}})
		return
	}
	res, err := s.OnPromptContext(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleMCPTool(w http.ResponseWriter, r *http.Request) {
	var req MCPToolRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	// 双向对齐宿主的 arguments 字段与历史 args 字段，插件业务代码读取 req.Arguments 或 req.Args 均可无缝命中
	if len(req.Arguments) > 0 && len(req.Args) == 0 {
		req.Args = req.Arguments
	} else if len(req.Args) > 0 && len(req.Arguments) == 0 {
		req.Arguments = req.Args
	}
	if s.OnMCPTool == nil {
		writeJSON(w, http.StatusNotImplemented, MCPToolResult{OK: false, IsError: true, Error: "插件未实现 mcp_tool 切面"})
		return
	}
	res, err := s.OnMCPTool(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusOK, MCPToolResult{OK: false, IsError: true, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleEntityHook(w http.ResponseWriter, r *http.Request) {
	var req EntityHookRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnEntityHook == nil {
		writeJSON(w, http.StatusOK, EntityHookResult{})
		return
	}
	res, err := s.OnEntityHook(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleScheduledJob(w http.ResponseWriter, r *http.Request) {
	var req ScheduledJobRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnScheduledJob == nil {
		writeJSON(w, http.StatusNotImplemented, ScheduledJobResult{OK: false, Error: "插件未实现 scheduled_job 切面"})
		return
	}
	res, err := s.OnScheduledJob(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusOK, ScheduledJobResult{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	var req WebhookRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnWebhook == nil {
		writeJSON(w, http.StatusNotImplemented, WebhookResult{Accepted: false, Summary: "插件未实现 webhook 切面"})
		return
	}
	res, err := s.OnWebhook(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleWorkspacePage(w http.ResponseWriter, r *http.Request) {
	var req WorkspacePageRequest
	if !s.readAndVerify(w, r, &req, func() string { return req.Config.Get("signingSecret") }) {
		return
	}
	if s.OnWorkspacePage == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]any{"ok": false, "error": "插件未实现 workspace_page 切面"})
		return
	}
	res, err := s.OnWorkspacePage(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
