package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"image-generator/internal/api"
	"image-generator/internal/config"
	"image-generator/internal/downloader"
)

// MCP Protocol types
type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
}

type MCPError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type InitializeParams struct {
	ProtocolVersion string `json:"protocolVersion"`
	Capabilities    struct {
		Extensions map[string]interface{} `json:"extensions,omitempty"`
	} `json:"capabilities"`
	ClientInfo map[string]string `json:"clientInfo"`
}

type InitializeResult struct {
	ProtocolVersion string            `json:"protocolVersion"`
	ServerInfo      map[string]string `json:"serverInfo"`
	Capabilities    map[string]bool   `json:"capabilities"`
}

type Tool struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	InputSchema InputSchema  `json:"inputSchema"`
}

type InputSchema struct {
	Type       string                    `json:"type"`
	Properties map[string]PropertySchema `json:"properties"`
	Required   []string                  `json:"required"`
}

type PropertySchema struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Enum        []string `json:"enum,omitempty"`
}

type CallToolParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type ToolResult struct {
	Content []ContentItem `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

var (
	cfg       *config.Config
	serverInfo = map[string]string{
		"name":    "image-generator-mcp",
		"version": "1.0.0",
	}
)

func main() {
	// Ignore SIGPIPE - we'll handle EOF from stdin instead
	signal.Ignore(syscall.SIGPIPE)

	// Load configuration
	var err error
	configPath := "config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err = config.Load(configPath)
	if err != nil {
		// Don't use fprintfStderr here as it might not be initialized yet
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Start MCP server via stdio
	serveStdio()
}

func serveStdio() {
	decoder := json.NewDecoder(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)

	fprintfStderr("MCP server started, waiting for messages...\n")

	msgCount := 0
	for {
		var req MCPRequest
		msgCount++

		fprintfStderr("Waiting for message #%d...\n", msgCount)

		if err := decoder.Decode(&req); err != nil {
			if err == io.EOF {
				fprintfStderr("Received EOF after %d messages, shutting down...\n", msgCount)
				break
			}
			fprintfStderr("Failed to decode request: %v\n", err)
			continue
		}

		fprintfStderr("Received request: %s (id: %v)\n", req.Method, req.ID)

		resp := handleRequest(&req)

		// If response is nil, it's a notification (no response needed)
		if resp != nil {
			// Encode response to JSON
			data, err := json.Marshal(resp)
			if err != nil {
				fprintfStderr("Failed to marshal response: %v\n", err)
				continue
			}

			fprintfStderr("Sending response: %s\n", string(data))

			// Write the response with a newline
			if _, err := writer.Write(data); err != nil {
				fprintfStderr("Failed to write response: %v\n", err)
				continue
			}
			if _, err := writer.WriteString("\n"); err != nil {
				fprintfStderr("Failed to write newline: %v\n", err)
				continue
			}

			// Flush to ensure the response is sent immediately
			if err := writer.Flush(); err != nil {
				fprintfStderr("Failed to flush: %v\n", err)
			}

			fprintfStderr("Sent response for: %s, waiting for next message...\n", req.Method)
		} else {
			fprintfStderr("Notification received, no response sent\n")
		}
	}

	fprintfStderr("Server exiting after %d messages\n", msgCount)
}

func handleRequest(req *MCPRequest) *MCPResponse {
	switch req.Method {
	case "initialize":
		return handleInitialize(req)
	case "initialized":
		// Notification that initialization is complete, no response needed
		fprintfStderr("Received initialized notification\n")
		return nil
	case "tools/list":
		return handleToolsList(req)
	case "tools/call":
		return handleToolCall(req)
	default:
		return &MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &MCPError{
				Code:    -32601,
				Message: fmt.Sprintf("Method not found: %s", req.Method),
			},
		}
	}
}

func handleInitialize(req *MCPRequest) *MCPResponse {
	// Parse initialize params to get client's protocol version
	var params InitializeParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		fprintfStderr("Failed to parse initialize params: %v\n", err)
	}

	// Use the client's protocol version, or default to our supported version
	protocolVersion := params.ProtocolVersion
	if protocolVersion == "" {
		protocolVersion = "2024-11-05"
	}

	fprintfStderr("Client protocol version: %s, responding with: %s\n", params.ProtocolVersion, protocolVersion)

	result := InitializeResult{
		ProtocolVersion: protocolVersion,
		ServerInfo:      serverInfo,
		Capabilities: map[string]bool{
			"tools": true,
		},
	}

	return &MCPResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}
}

func handleToolsList(req *MCPRequest) *MCPResponse {
	tools := []Tool{
		{
			Name:        "generate_image",
			Description: "Generate an image from a text prompt using WaveSpeed.ai API",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]PropertySchema{
					"prompt": {
						Type:        "string",
						Description: "Text description of the image to generate",
					},
					"width": {
						Type:        "number",
						Description: "Image width in pixels (default: 1024)",
					},
					"height": {
						Type:        "number",
						Description: "Image height in pixels (default: 1024)",
					},
					"format": {
						Type:        "string",
						Description: "Output format",
						Enum:        []string{"png", "jpeg", "webp"},
					},
					"output": {
						Type:        "string",
						Description: "Output file path (optional, default: output/image_TIMESTAMP.ext)",
					},
				},
				Required: []string{"prompt"},
			},
		},
	}

	return &MCPResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  map[string]interface{}{
			"tools": tools,
		},
	}
}

func handleToolCall(req *MCPRequest) *MCPResponse {
	var params CallToolParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &MCPError{
				Code:    -32602,
				Message: "Invalid params",
			},
		}
	}

	switch params.Name {
	case "generate_image":
		return handleGenerateImage(req.ID, &params)
	default:
		return &MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: ToolResult{
				Content: []ContentItem{
					{
						Type: "text",
						Text: fmt.Sprintf("Unknown tool: %s", params.Name),
					},
				},
				IsError: true,
			},
		}
	}
}

func handleGenerateImage(id interface{}, params *CallToolParams) *MCPResponse {
	prompt, ok := params.Arguments["prompt"].(string)
	if !ok || prompt == "" {
		return &MCPResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: ToolResult{
				Content: []ContentItem{
					{
						Type: "text",
						Text: "Error: prompt is required and must be a string",
					},
				},
				IsError: true,
			},
		}
	}

	width := 1024
	if w, ok := params.Arguments["width"].(float64); ok {
		width = int(w)
	}

	height := 1024
	if h, ok := params.Arguments["height"].(float64); ok {
		height = int(h)
	}

	format := "png"
	if f, ok := params.Arguments["format"].(string); ok {
		format = f
	}

	output := ""
	if o, ok := params.Arguments["output"].(string); ok {
		output = o
	}

	// Create API client
	client := api.NewClient(cfg.WaveSpeed.APIKey, cfg.WaveSpeed.BaseURL, cfg.WaveSpeed.Model)

	// Prepare request
	size := fmt.Sprintf("%d*%d", width, height)
	req := api.GenerationRequest{
		Prompt:       prompt,
		Size:         size,
		OutputFormat: format,
	}

	// Generate image
	imageURL, err := client.Generate(req)
	if err != nil {
		return &MCPResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: ToolResult{
				Content: []ContentItem{
					{
						Type: "text",
						Text: fmt.Sprintf("Failed to generate image: %v", err),
					},
				},
				IsError: true,
			},
		}
	}

	// Download image
	dl := downloader.New("output")
	imagePath, err := dl.Download(imageURL, format, output)
	if err != nil {
		return &MCPResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: ToolResult{
				Content: []ContentItem{
					{
						Type: "text",
						Text: fmt.Sprintf("Failed to download image: %v", err),
					},
				},
				IsError: true,
			},
		}
	}

	// Get absolute path
	absPath, err := filepath.Abs(imagePath)
	if err != nil {
		absPath = imagePath
	}

	// Success response
	resultText := fmt.Sprintf("✓ Image generated successfully!\n\nPrompt: %s\nSize: %dx%d\nFormat: %s\nSaved to: %s",
		prompt, width, height, format, absPath)

	return &MCPResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result: ToolResult{
			Content: []ContentItem{
				{
					Type: "text",
					Text: resultText,
				},
			},
		},
	}
}

func fprintfStderr(format string, a ...interface{}) {
	fmt.Fprintf(os.Stderr, format, a...)
}
