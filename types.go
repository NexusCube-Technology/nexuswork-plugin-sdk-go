package sdk

import (
	"encoding/json"
	"strings"
)

// ==================== Manifest 与配置契约（Protocol v1.1） ====================

// ConfigFieldOption 配置下拉选项或外部字段模式选项
type ConfigFieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ConfigFieldSpec 声明式插件连接配置字段
type ConfigFieldSpec struct {
	Key          string              `json:"key"`
	Label        string              `json:"label"`
	Type         string              `json:"type"` // text | url | password | textarea | boolean | select | entity_mapping
	Required     bool                `json:"required,omitempty"`
	Secret       bool                `json:"secret,omitempty"`
	Advanced     bool                `json:"advanced,omitempty"`
	DefaultValue string              `json:"defaultValue,omitempty"`
	Placeholder  string              `json:"placeholder,omitempty"`
	HelpText     string              `json:"helpText,omitempty"`
	Options      []ConfigFieldOption `json:"options,omitempty"`
}

// GuardCheckSpec 外部门禁校验声明
type GuardCheckSpec struct {
	CapabilityKey string `json:"capabilityKey"`
	DisplayName   string `json:"displayName"`
	Description   string `json:"description"`
}

// ActionParamSpec 外部动作参数声明
type ActionParamSpec struct {
	Key          string              `json:"key"`
	Label        string              `json:"label"`
	Type         string              `json:"type"` // text | textarea | boolean | select
	Required     bool                `json:"required,omitempty"`
	DefaultValue string              `json:"defaultValue,omitempty"`
	Placeholder  string              `json:"placeholder,omitempty"`
	HelpText     string              `json:"helpText,omitempty"`
	Options      []ConfigFieldOption `json:"options,omitempty"`
}

// ActionSpec 受控外部动作声明
type ActionSpec struct {
	ActionKey           string            `json:"actionKey"`
	DisplayName         string            `json:"displayName"`
	Description         string            `json:"description"`
	Danger              bool              `json:"danger,omitempty"`
	AllowAgentConfigKey string            `json:"allowAgentConfigKey,omitempty"`
	Params              []ActionParamSpec `json:"params,omitempty"`
}

// MCPToolSpec 向 AI 智能体暴露的独立 MCP 工具声明
type MCPToolSpec struct {
	Name                string         `json:"name"`
	Description         string         `json:"description"`
	InputSchema         map[string]any `json:"inputSchema,omitempty"`
	EntityScoped        bool           `json:"entityScoped,omitempty"`
	ReadOnly            bool           `json:"readOnly,omitempty"`
	Danger              bool           `json:"danger,omitempty"`
	AllowAgentConfigKey string         `json:"allowAgentConfigKey,omitempty"`
}

// WorkspacePageSpec 工作空间独立扩展页面声明
type WorkspacePageSpec struct {
	PageKey     string `json:"pageKey"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	Icon        string `json:"icon,omitempty"`
	Order       int    `json:"order,omitempty"`
}

// ScheduledJobSpec 宿主托管定时巡检任务声明
type ScheduledJobSpec struct {
	JobKey          string `json:"jobKey"`
	DisplayName     string `json:"displayName"`
	Description     string `json:"description,omitempty"`
	IntervalSeconds int    `json:"intervalSeconds"`
}

// RuntimeSpec 远程插件容器化运行声明
type RuntimeSpec struct {
	Type        string            `json:"type"` // container | external
	Image       string            `json:"image,omitempty"`
	Port        int               `json:"port,omitempty"`
	HealthPath  string            `json:"healthPath,omitempty"`
	CPULimit    string            `json:"cpuLimit,omitempty"`
	MemoryLimit string            `json:"memoryLimit,omitempty"`
	Env         map[string]string `json:"env,omitempty"`
}

// Manifest 远程 HTTP 插件自描述清单
type Manifest struct {
	Key               string              `json:"key"`
	DisplayName       string              `json:"displayName"`
	Category          string              `json:"category"`
	CategoryLabel     string              `json:"categoryLabel"`
	Description       string              `json:"description"`
	Author            string              `json:"author,omitempty"`
	Version           string              `json:"version,omitempty"`
	IconURL           string              `json:"iconUrl,omitempty"`
	HomepageURL       string              `json:"homepageUrl,omitempty"`
	ReadmeMarkdown    string              `json:"readmeMarkdown,omitempty"`
	Tags              []string            `json:"tags,omitempty"`
	Runtime           *RuntimeSpec        `json:"runtime,omitempty"`
	Traits            []string            `json:"traits"`
	ConfigSchema      []ConfigFieldSpec   `json:"configSchema"`
	GuardChecks       []GuardCheckSpec    `json:"guardChecks,omitempty"`
	Actions           []ActionSpec        `json:"actions,omitempty"`
	MCPTools          []MCPToolSpec       `json:"mcpTools,omitempty"`
	Pages             []WorkspacePageSpec `json:"pages,omitempty"`
	EntityHooks       []string            `json:"entityHooks,omitempty"`
	ScheduledJobs     []ScheduledJobSpec  `json:"scheduledJobs,omitempty"`
	SupportsWebhook   bool                `json:"supportsWebhook,omitempty"`
	SupportsMultiInst bool                `json:"supportsMultiInstance,omitempty"`
}

// ==================== 动态同步元数据与声明式实体镜像（Protocol v1.1） ====================

// ExternalSyncSourceType 外部动态发现的实体/规划对象类型
type ExternalSyncSourceType struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	SubLabel        string              `json:"subLabel,omitempty"`
	Kind            string              `json:"kind,omitempty"` // project | sprint | version | issue | custom
	AllowFieldModes []ConfigFieldOption `json:"allowFieldModes,omitempty"`
}

// ExternalSyncField 外部动态发现的字段定义
type ExternalSyncField struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// ExternalSyncSchema 外部平台自省元数据（由 POST /health 返回，驱动前端 entity_mapping 控件）
type ExternalSyncSchema struct {
	BoardType   string                   `json:"boardType,omitempty"` // scrum | kanban | generic
	Projects    []ConfigFieldOption      `json:"projects,omitempty"`
	SourceTypes []ExternalSyncSourceType `json:"sourceTypes,omitempty"`
	Priorities  []string                 `json:"priorities,omitempty"`
	Fields      []ExternalSyncField      `json:"fields,omitempty"`
	Statuses    []string                 `json:"statuses,omitempty"`
	RefreshedAt string                   `json:"refreshedAt,omitempty"`
}

// EntityMappingConfig 前端通用 entity_mapping 控件落库的动态映射配置结构
type EntityMappingConfig struct {
	TypeMap          map[string]string `json:"typeMap"`
	PriorityMap      map[string]string `json:"priorityMap,omitempty"`
	FieldMappings    map[string]string `json:"fieldMappings,omitempty"`
	RebuildHierarchy *bool             `json:"rebuildHierarchy,omitempty"`
}

// ShouldRebuildHierarchy 判断是否开启父子层级与归属关系自动挂载（默认开启）
func (c EntityMappingConfig) ShouldRebuildHierarchy() bool {
	if c.RebuildHierarchy == nil {
		return true
	}
	return *c.RebuildHierarchy
}

// ParseEntityMappingConfig 解析并容错初始化 entity_mapping 配置 JSON
func ParseEntityMappingConfig(raw string) EntityMappingConfig {
	out := EntityMappingConfig{
		TypeMap:       map[string]string{},
		PriorityMap:   map[string]string{},
		FieldMappings: map[string]string{},
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return out
	}
	var parsed EntityMappingConfig
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return out
	}
	if parsed.TypeMap != nil {
		out.TypeMap = parsed.TypeMap
	}
	if parsed.PriorityMap != nil {
		out.PriorityMap = parsed.PriorityMap
	}
	if parsed.FieldMappings != nil {
		out.FieldMappings = parsed.FieldMappings
	}
	out.RebuildHierarchy = parsed.RebuildHierarchy
	return out
}

// EntitySyncParentLink 声明式实体同步时的外部上级或关联边声明
type EntitySyncParentLink struct {
	ResourceType            string `json:"resourceType"`
	ExternalID              string `json:"externalId"`
	RelationType            string `json:"relationType,omitempty"` // CONTAINS | RELATES_TO | DEPENDS_ON
	ReplaceSameResourceType bool   `json:"replaceSameResourceType,omitempty"`
}

// EntityUpsertSpec 声明式幂等镜像同步实体载荷
type EntityUpsertSpec struct {
	ExternalID     string                 `json:"externalId"`
	ResourceType   string                 `json:"resourceType"`
	ExternalURL    string                 `json:"externalUrl,omitempty"`
	EntityTypeKey  string                 `json:"entityTypeKey"`
	Title          string                 `json:"title"`
	Description    string                 `json:"description,omitempty"`
	Priority       string                 `json:"priority,omitempty"` // P0 | P1 | P2 | P3
	SprintLabel    string                 `json:"sprintLabel,omitempty"`
	DueDate        string                 `json:"dueDate,omitempty"`
	ExternalStatus string                 `json:"externalStatus,omitempty"`
	Attributes     map[string]string      `json:"attributes,omitempty"`
	ParentLinks    []EntitySyncParentLink `json:"parentLinks,omitempty"`
	SyncHash       string                 `json:"syncHash,omitempty"`
	Meta           map[string]any         `json:"meta,omitempty"`
}

// ==================== 切面请求与响应协议 ====================

// ConfigMap 合并后的明文与解密凭据配置访问器
type ConfigMap map[string]string

// Get 读取并去除首尾空白的配置值
func (c ConfigMap) Get(key string) string {
	if c == nil {
		return ""
	}
	return strings.TrimSpace(c[key])
}

// GetBool 读取布尔配置值（true/1/yes/on 为 true）
func (c ConfigMap) GetBool(key string) bool {
	switch strings.ToLower(c.Get(key)) {
	case "true", "1", "yes", "on":
		return true
	default:
		return false
	}
}

// ExternalLinkSnapshot 实体或祖先上已绑定的外部资源快照
type ExternalLinkSnapshot struct {
	LinkID           string         `json:"linkId"`
	PluginInstanceID string         `json:"pluginInstanceId"`
	PluginKey        string         `json:"pluginKey"`
	ResourceType     string         `json:"resourceType"`
	ExternalID       string         `json:"externalId"`
	Title            string         `json:"title"`
	URL              string         `json:"url"`
	Status           string         `json:"status"`
	Meta             map[string]any `json:"meta,omitempty"`
	InheritedFrom    string         `json:"inheritedFrom,omitempty"`
}

// EntityContext 宿主透传的实体上下文
type EntityContext struct {
	WorkspaceID        string                 `json:"WorkspaceID"`
	WorkspaceSlug      string                 `json:"WorkspaceSlug"`
	EntityID           string                 `json:"EntityID"`
	EntityCode         string                 `json:"EntityCode"`
	TypeKey            string                 `json:"TypeKey"`
	TypeDisplayName    string                 `json:"TypeDisplayName"`
	Title              string                 `json:"Title"`
	Description        string                 `json:"Description"`
	CurrentNodeID      string                 `json:"CurrentNodeID"`
	Attributes         map[string]string      `json:"Attributes"`
	AncestorAttributes map[string]string      `json:"AncestorAttributes"`
	DirectLinks        []ExternalLinkSnapshot `json:"DirectLinks"`
	InheritedLinks     []ExternalLinkSnapshot `json:"InheritedLinks"`
}

// HealthRequest POST /health 连通性探测请求
type HealthRequest struct {
	PluginKey string    `json:"pluginKey"`
	Workspace string    `json:"workspace"`
	Instance  string    `json:"instance"`
	Config    ConfigMap `json:"config"`
}

// HealthResponse GET / POST /health 响应
type HealthResponse struct {
	OK          bool                `json:"ok"`
	PluginKey   string              `json:"pluginKey,omitempty"`
	Version     string              `json:"version,omitempty"`
	Message     string              `json:"message,omitempty"`
	Meta        map[string]any      `json:"meta,omitempty"`
	GuardChecks []GuardCheckSpec    `json:"guardChecks,omitempty"`
	Actions     []ActionSpec        `json:"actions,omitempty"`
	MCPTools    []MCPToolSpec       `json:"mcpTools,omitempty"`
	Pages       []WorkspacePageSpec `json:"pages,omitempty"`
	SyncSchema  *ExternalSyncSchema `json:"syncSchema,omitempty"`
}

// ResourcesRequest POST /resources 搜索外部资源请求
type ResourcesRequest struct {
	PluginKey    string    `json:"pluginKey"`
	Workspace    string    `json:"workspace"`
	ResourceType string    `json:"resourceType"`
	Query        string    `json:"query"`
	Config       ConfigMap `json:"config"`
}

// ResourceSearchItem 外部资源候选项
type ResourceSearchItem struct {
	ExternalID string         `json:"externalId"`
	Title      string         `json:"title"`
	Subtitle   string         `json:"subtitle,omitempty"`
	URL        string         `json:"url,omitempty"`
	Meta       map[string]any `json:"meta,omitempty"`
}

// ResourcesResponse POST /resources 响应
type ResourcesResponse struct {
	Items []ResourceSearchItem `json:"items"`
}

// PanelBadge 面板状态徽章
type PanelBadge struct {
	Label string `json:"label"`
	Tone  string `json:"tone"` // neutral | info | success | warning | danger
}

// PanelItem 面板列表项
type PanelItem struct {
	Key         string      `json:"key"`
	Kind        string      `json:"kind"`
	Title       string      `json:"title"`
	Subtitle    string      `json:"subtitle,omitempty"`
	URL         string      `json:"url,omitempty"`
	StatusBadge *PanelBadge `json:"statusBadge,omitempty"`
	Meta        []string    `json:"meta,omitempty"`
}

// PanelMetricItem L2 指标卡单项
type PanelMetricItem struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Hint  string `json:"hint,omitempty"`
	Tone  string `json:"tone,omitempty"` // default | success | warning | danger | info
}

// PanelUIBlock L2 声明式安全富组件块
type PanelUIBlock struct {
	Type     string            `json:"type"` // markdown | metrics | table | callout
	Title    string            `json:"title,omitempty"`
	Tone     string            `json:"tone,omitempty"`
	Markdown string            `json:"markdown,omitempty"`
	Metrics  []PanelMetricItem `json:"metrics,omitempty"`
	Columns  []string          `json:"columns,omitempty"`
	Rows     [][]string        `json:"rows,omitempty"`
}

// PanelSandboxEmbed L3 沙箱 iframe 嵌入声明
type PanelSandboxEmbed struct {
	URL    string `json:"url"`
	Title  string `json:"title,omitempty"`
	Height int    `json:"height,omitempty"`
}

// PanelSection 面板分组 Tab
type PanelSection struct {
	Key      string             `json:"key"`
	Label    string             `json:"label"`
	Count    int                `json:"count,omitempty"`
	EmptyTip string             `json:"emptyTip,omitempty"`
	MoreURL  string             `json:"moreUrl,omitempty"`
	MoreText string             `json:"moreText,omitempty"`
	Items    []PanelItem        `json:"items"`
	Blocks   []PanelUIBlock     `json:"blocks,omitempty"`
	Embed    *PanelSandboxEmbed `json:"embed,omitempty"`
}

// PanelAction 面板受控动作按钮
type PanelAction struct {
	ActionKey     string            `json:"actionKey"`
	Label         string            `json:"label"`
	Description   string            `json:"description,omitempty"`
	Tone          string            `json:"tone,omitempty"` // primary | default | danger
	ConfirmText   string            `json:"confirmText,omitempty"`
	DefaultParams map[string]string `json:"defaultParams,omitempty"`
	Params        []ActionParamSpec `json:"params,omitempty"`
	Placement     string            `json:"placement,omitempty"`
	ContextLabel  string            `json:"contextLabel,omitempty"`
	StatusBadge   *PanelBadge       `json:"statusBadge,omitempty"`
	ExternalURL   string            `json:"externalUrl,omitempty"`
}

// PanelRequest POST /panel 实体面板请求
type PanelRequest struct {
	PluginKey string        `json:"pluginKey"`
	Workspace string        `json:"workspace"`
	Entity    EntityContext `json:"entity"`
	Config    ConfigMap     `json:"config"`
}

// PanelResourceView 多资源绑定时单个资源（如单个 Jenkins Job / Git 仓库）的独立卡片视图
type PanelResourceView struct {
	ResourceID     string               `json:"resourceId"`
	Title          string               `json:"title"`
	Subtitle       string               `json:"subtitle,omitempty"`
	BoundResource  ExternalLinkSnapshot `json:"boundResource"`
	WebhookManaged bool                 `json:"webhookManaged,omitempty"`
	WebhookHookID  string               `json:"webhookHookId,omitempty"`
	Sections       []PanelSection       `json:"sections,omitempty"`
	Items          []PanelItem          `json:"items"`
	Actions        []PanelAction        `json:"actions,omitempty"`
	Warning        string               `json:"warning,omitempty"`
}

// PanelCard POST /panel 实体面板响应
type PanelCard struct {
	Headline                string                 `json:"headline"`
	Subtitle                string                 `json:"subtitle,omitempty"`
	BoundResource           *ExternalLinkSnapshot  `json:"boundResource,omitempty"`
	BoundResources          []ExternalLinkSnapshot `json:"boundResources,omitempty"`
	CanBindResource         bool                   `json:"canBindResource,omitempty"`
	BindResourceType        string                 `json:"bindResourceType,omitempty"`
	BindResourceCardinality string                 `json:"bindResourceCardinality,omitempty"` // single | multiple
	BindResourceHint        string                 `json:"bindResourceHint,omitempty"`
	ResourceViews           []PanelResourceView    `json:"resourceViews,omitempty"`
	Sections                []PanelSection         `json:"sections,omitempty"`
	Items                   []PanelItem            `json:"items"`
	Blocks                  []PanelUIBlock         `json:"blocks,omitempty"`
	Embed                   *PanelSandboxEmbed     `json:"embed,omitempty"`
	Actions                 []PanelAction          `json:"actions,omitempty"`
	Warning                 string                 `json:"warning,omitempty"`
}

// ExternalLinkUpsert 动作执行后期望更新或绑定的外部链接
type ExternalLinkUpsert struct {
	ResourceType          string         `json:"resourceType"`
	ExternalID            string         `json:"externalId"`
	Title                 string         `json:"title"`
	URL                   string         `json:"url"`
	Status                string         `json:"status"`
	Meta                  map[string]any `json:"meta,omitempty"`
	ReplaceByResourceType bool           `json:"replaceByResourceType,omitempty"`
}

// ActionRequest POST /action 受控外部动作请求
type ActionRequest struct {
	PluginKey string            `json:"pluginKey"`
	Workspace string            `json:"workspace"`
	Entity    EntityContext     `json:"entity"`
	ActionKey string            `json:"actionKey"`
	Params    map[string]string `json:"params"`
	Config    ConfigMap         `json:"config"`
}

// ActionResult POST /action 响应
type ActionResult struct {
	OK               bool                 `json:"ok"`
	Message          string               `json:"message"`
	ExternalURL      string               `json:"externalUrl,omitempty"`
	Data             map[string]any       `json:"data,omitempty"`
	AttributeUpdates map[string]string    `json:"attributeUpdates,omitempty"`
	UpsertLinks      []ExternalLinkUpsert `json:"upsertLinks,omitempty"`
	EntityUpserts    []EntityUpsertSpec   `json:"entityUpserts,omitempty"`
}

// GuardRequest POST /guard 流转守卫请求
type GuardRequest struct {
	PluginKey     string            `json:"pluginKey"`
	Workspace     string            `json:"workspace"`
	Entity        EntityContext     `json:"entity"`
	CapabilityKey string            `json:"capabilityKey"`
	Params        map[string]string `json:"params"`
	Config        ConfigMap         `json:"config"`
}

// GuardCheckResult POST /guard 响应
type GuardCheckResult struct {
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

// PromptContextRequest POST /prompt-context 请求
type PromptContextRequest struct {
	PluginKey string        `json:"pluginKey"`
	Workspace string        `json:"workspace"`
	Entity    EntityContext `json:"entity"`
	Config    ConfigMap     `json:"config"`
}

// PromptContextSnippet 5 层 Prompt 动态注入片段
type PromptContextSnippet struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Priority int    `json:"priority,omitempty"`
}

// PromptContextResponse POST /prompt-context 响应
type PromptContextResponse struct {
	Snippets []PromptContextSnippet `json:"snippets"`
}

// MCPToolRequest POST /mcp-tool 独立 MCP 工具请求（宿主协议标准键名为 arguments，同时兼容 args）
type MCPToolRequest struct {
	PluginKey string         `json:"pluginKey"`
	Workspace string         `json:"workspace"`
	ToolName  string         `json:"toolName"`
	Arguments map[string]any `json:"arguments,omitempty"`
	Args      map[string]any `json:"args,omitempty"`
	Entity    *EntityContext `json:"entity,omitempty"`
	Config    ConfigMap      `json:"config"`
}

// MCPToolResult POST /mcp-tool 响应
type MCPToolResult struct {
	OK      bool           `json:"ok"`
	Text    string         `json:"text,omitempty"`
	Data    map[string]any `json:"data,omitempty"`
	Error   string         `json:"error,omitempty"`
	IsError bool           `json:"isError,omitempty"`
}

// EntityHookInput 实体生命周期钩子载荷
type EntityHookInput struct {
	Hook               string            `json:"hook"`
	WorkspaceSlug      string            `json:"workspace"`
	EntityCode         string            `json:"entityCode,omitempty"`
	EntityTypeKey      string            `json:"entityTypeKey"`
	CurrentNodeID      string            `json:"currentNodeId,omitempty"`
	ActorType          string            `json:"actorType,omitempty"`
	ActorName          string            `json:"actorName,omitempty"`
	Title              string            `json:"title,omitempty"`
	Description        string            `json:"description,omitempty"`
	Priority           string            `json:"priority,omitempty"`
	SprintLabel        string            `json:"sprintLabel,omitempty"`
	DueDate            string            `json:"dueDate,omitempty"`
	Attributes         map[string]string `json:"attributes,omitempty"`
	ExistingTitle      string            `json:"existingTitle,omitempty"`
	ExistingAttributes map[string]string `json:"existingAttributes,omitempty"`
	FromNodeID         string            `json:"fromNodeId,omitempty"`
	FromNodeName       string            `json:"fromNodeName,omitempty"`
	ToNodeID           string            `json:"toNodeId,omitempty"`
	ToNodeName         string            `json:"toNodeName,omitempty"`
	Note               string            `json:"note,omitempty"`
}

// EntityHookRequest POST /entity-hook 请求
type EntityHookRequest struct {
	PluginKey string          `json:"pluginKey"`
	Workspace string          `json:"workspace"`
	Instance  string          `json:"instance"`
	Hook      string          `json:"hook"`
	Input     EntityHookInput `json:"input"`
	Config    ConfigMap       `json:"config"`
}

// EntityHookResult POST /entity-hook 响应
type EntityHookResult struct {
	Reject           bool              `json:"reject,omitempty"`
	RejectReason     string            `json:"rejectReason,omitempty"`
	SetTitle         string            `json:"setTitle,omitempty"`
	SetDescription   *string           `json:"setDescription,omitempty"`
	SetPriority      string            `json:"setPriority,omitempty"`
	SetSprintLabel   *string           `json:"setSprintLabel,omitempty"`
	SetDueDate       *string           `json:"setDueDate,omitempty"`
	SetAttributes    map[string]string `json:"setAttributes,omitempty"`
	RemoveAttributes []string          `json:"removeAttributes,omitempty"`
}

// ScheduledJobRequest POST /scheduled-job 请求
type ScheduledJobRequest struct {
	PluginKey string    `json:"pluginKey"`
	Workspace string    `json:"workspace"`
	Instance  string    `json:"instance"`
	JobKey    string    `json:"jobKey"`
	Config    ConfigMap `json:"config"`
}

// ScheduledJobResult POST /scheduled-job 响应
type ScheduledJobResult struct {
	OK            bool               `json:"ok"`
	Summary       string             `json:"summary,omitempty"`
	Error         string             `json:"error,omitempty"`
	EntityUpserts []EntityUpsertSpec `json:"entityUpserts,omitempty"`
}

// WebhookRequest POST /webhook 请求（宿主已透传外部原始 Header 与 Body）
type WebhookRequest struct {
	PluginKey string            `json:"pluginKey"`
	Workspace string            `json:"workspace"`
	Instance  string            `json:"instance"`
	Headers   map[string]string `json:"headers"`
	Body      string            `json:"body"`
	Config    ConfigMap         `json:"config"`
}

// WebhookResult POST /webhook 响应
type WebhookResult struct {
	Accepted      bool               `json:"accepted"`
	EventType     string             `json:"eventType"`
	Summary       string             `json:"summary"`
	ExternalID    string             `json:"externalId,omitempty"`
	ResourceType  string             `json:"resourceType,omitempty"`
	Status        string             `json:"status,omitempty"`
	URL           string             `json:"url,omitempty"`
	BranchName    string             `json:"branchName,omitempty"`
	RepoPath      string             `json:"repoPath,omitempty"`
	Meta          map[string]any     `json:"meta,omitempty"`
	NotifyTitle   string             `json:"notifyTitle,omitempty"`
	NotifyBody    string             `json:"notifyBody,omitempty"`
	EntityUpserts []EntityUpsertSpec `json:"entityUpserts,omitempty"`
}

// WorkspacePageRequest POST /workspace-page 请求
type WorkspacePageRequest struct {
	PluginKey string            `json:"pluginKey"`
	Workspace string            `json:"workspace"`
	PageKey   string            `json:"pageKey"`
	Query     map[string]string `json:"query"`
	Config    ConfigMap         `json:"config"`
}

// WorkspacePageContent POST /workspace-page 响应
type WorkspacePageContent struct {
	PageKey     string             `json:"pageKey"`
	Title       string             `json:"title"`
	Subtitle    string             `json:"subtitle,omitempty"`
	Blocks      []PanelUIBlock     `json:"blocks,omitempty"`
	Sections    []PanelSection     `json:"sections,omitempty"`
	Embed       *PanelSandboxEmbed `json:"embed,omitempty"`
	Warning     string             `json:"warning,omitempty"`
	RefreshedAt string             `json:"refreshedAt,omitempty"`
}
