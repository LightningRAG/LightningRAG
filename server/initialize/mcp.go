package initialize

import (
	"github.com/LightningRAG/LightningRAG/server/global"
	mcpTool "github.com/LightningRAG/LightningRAG/server/mcp"
	"github.com/LightningRAG/LightningRAG/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/mark3labs/mcp-go/server"
)

func McpRun() *server.SSEServer {
	config := global.LRAG_CONFIG.MCP

	s := server.NewMCPServer(
		config.Name,
		config.Version,
	)

	global.LRAG_MCP_SERVER = s

	mcpTool.RegisterAllTools(s)

	return server.NewSSEServer(s,
		server.WithSSEEndpoint(config.SSEPath),
		server.WithMessageEndpoint(config.MessagePath),
		server.WithBaseURL(config.UrlPrefix))
}

// mountMcp 将 MCP 服务挂载到主路由。MCP 工具可写入管理端数据与代码文件，因此与管理端 API 使用相同的 JWT + Casbin 鉴权。
func mountMcp(r gin.IRouter, sseServer *server.SSEServer) {
	config := global.LRAG_CONFIG.MCP

	g := r.Group("")
	g.Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())
	g.GET(config.SSEPath, gin.WrapH(sseServer.SSEHandler()))
	g.POST(config.MessagePath, gin.WrapH(sseServer.MessageHandler()))
}
