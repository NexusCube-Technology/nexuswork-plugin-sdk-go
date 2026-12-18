# nexuswork-plugin-sdk-go

[NexusWork](https://github.com/NexusCube-Technology/nexuswork-registry) 官方远程 HTTP 插件 Go SDK（Protocol v1.1，纯 Go 标准库，零外部依赖，Apache-2.0 协议）。

## 核心能力

- **完整协议类型**：覆盖 `Manifest`、动态元数据自省 `ExternalSyncSchema`、声明式幂等实体同步 `EntityUpsertSpec`、L2 富组件卡片 `PanelCard`、受控动作 `ActionResult`、工作流门禁 `GuardCheckResult`、5 层 Prompt 注入 `PromptContextSnippet`、分权 MCP 工具 `MCPToolResult`、生命周期钩子 `EntityHookResult`、定时巡检 `ScheduledJobResult` 与入站 `WebhookResult`。
- **零样板服务端基座**：`sdk.NewServer(manifest)` 自动暴露 `/manifest.json`、`/health` 及全部协议切面端点，内置双向 HMAC-SHA256 验签防重放与优雅退出。
- **内置安全与同步工具**：`ComputeSyncHash`（防回环指纹）、`MaskSensitiveText`（密钥/Token 脱敏）、`ParseEntityMappingConfig`（双边动态映射配置解析）。

## 快速开始

```go
package main

import (
	"context"
	"log"

	sdk "github.com/NexusCube-Technology/nexuswork-plugin-sdk-go"
)

func main() {
	srv := sdk.NewServer(sdk.Manifest{
		Key:         "my_plugin",
		DisplayName: "我的插件",
		Version:     "1.0.0",
		Category:    "registry",
		Traits:      []string{"entity_panel"},
	})
	srv.OnHealth = func(_ context.Context, req sdk.HealthRequest) (*sdk.HealthResponse, error) {
		return &sdk.HealthResponse{OK: true, Message: "连通正常"}, nil
	}
	log.Fatal(srv.ListenAndServe(""))
}
```
