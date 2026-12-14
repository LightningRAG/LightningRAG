package client

import (
	"context"
	"errors"
	mcpClient "github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// NewClient 创建并初始化 MCP 客户端。token 为登录用户的 x-token，仅用于内置 MCP 服务；连接外部服务时传空字符串。
func NewClient(baseUrl, name, version, serverName, token string) (*mcpClient.Client, error) {
	headers := map[string]string{}
	if token != "" {
		headers["x-token"] = token
	}
	client, err := mcpClient.NewSSEMCPClient(baseUrl, mcpClient.WithHeaders(headers))
	if err != nil {
		return nil, err
	}

	ctx := context.Background()

	// 启动client
	if err := client.Start(ctx); err != nil {
		return nil, err
	}

	// 初始化
	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    name,
		Version: version,
	}

	result, err := client.Initialize(ctx, initRequest)
	if err != nil {
		return nil, err
	}
	if result.ServerInfo.Name != serverName {
		return nil, errors.New("server name mismatch")
	}
	return client, nil
}
