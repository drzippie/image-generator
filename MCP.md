# MCP Server - Image Generator

Model Context Protocol (MCP) server for generating images with Claude Desktop.

## Testing with MCP Inspector

You can test the MCP server locally using the official MCP Inspector tool:

```bash
npx -y @modelcontextprotocol/inspector /path/to/mcp-server /path/to/config.yaml
```

Example:
```bash
npx -y @modelcontextprotocol/inspector ./mcp-server config.yaml
```

This will:
- Start a local web interface to test the MCP server
- Show available tools and their schemas
- Allow you to call the `generate_image` tool interactively
- Display requests and responses in real-time

## Quick Start

### 1. Build the MCP Server

```bash
go build -o mcp-server ./cmd/mcp-server
```

### 2. Configure Claude Desktop

Edit the Claude Desktop configuration file:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
**Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "image-generator": {
      "command": "/absolute/path/to/image-generator/mcp-server",
      "args": ["/absolute/path/to/image-generator/config.yaml"]
    }
  }
}
```

**Important**: Use absolute paths for both the binary and config file.

### 3. Restart Claude Desktop

Completely quit and restart Claude Desktop.

## Usage Examples

Once configured, you can generate images directly in Claude:

```
Generate an image of a sunset over the ocean
```

```
Create a 512x512 image of a cat wearing sunglasses
```

```
Make a JPEG image of a red car and save it as car.jpg
```

```
Generate a landscape and save it to ~/Pictures/mountain.png
```

## Available Tool

### `generate_image`

**Parameters:**
- `prompt` (required, string): Text description of the image
- `width` (optional, number): Image width in pixels (default: 1024)
- `height` (optional, number): Image height in pixels (default: 1024)
- `format` (optional, string): Output format - "png", "jpeg", "webp" (default: "png")
- `output` (optional, string): Custom output file path

## Testing

### Option 1: MCP Inspector (Recommended)

Use the official MCP Inspector for interactive testing:

```bash
npx -y @modelcontextprotocol/inspector ./mcp-server config.yaml
```

This opens a web interface where you can:
- View server info and available tools
- Test the `generate_image` tool with different parameters
- See real-time request/response logs
- Debug any issues

### Option 2: Command Line Testing

Test directly via stdin/stdout:

```bash
# Initialize
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | ./mcp-server config.yaml

# List tools
echo '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' | ./mcp-server config.yaml

# Generate image
echo '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"generate_image","arguments":{"prompt":"a sunset"}}}' | ./mcp-server config.yaml
```

## Troubleshooting

**Tool doesn't appear in Claude:**
- Check Claude Desktop's developer logs (Help > Developer > View Logs)
- Verify paths in config file are absolute
- Ensure the `mcp-server` binary has execute permissions: `chmod +x mcp-server`

**Configuration errors:**
- Verify `config.yaml` exists and contains a valid API key
- Check file permissions

**Generation failures:**
- Verify your WaveSpeed API key is valid
- Check you have sufficient credits/quota
- See Claude Desktop logs for detailed error messages

## Technical Details

- **Protocol**: MCP (Model Context Protocol) version 2024-11-05
- **Transport**: stdio (JSON-RPC over stdin/stdout)
- **Tools**: `generate_image`
- **Integration**: Uses the same `internal/` packages as the CLI tool
