# Image Generator

A CLI tool and MCP server to generate images using the WaveSpeed.ai API.

## Features

- **CLI Tool**: Generate images from command line with customizable parameters
- **MCP Server**: Integrate with Claude Desktop for AI-powered image generation
- Customizable image size and format
- Multiple output formats (PNG, JPEG, WebP)
- Uses `wavespeed-ai/z-image/turbo` model by default (fast and cost-effective)
- Custom output paths with automatic directory creation

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd image-generator
```

2. Install dependencies:
```bash
go mod download
```

3. Build the application:
```bash
go build -o imgen
```

## Configuration

1. Copy the example configuration file:
```bash
cp config.example.yaml config.yaml
```

2. Edit `config.yaml` and add your WaveSpeed API key:
```yaml
wavespeed:
  api_key: "your_api_key_here"
  model: "wavespeed-ai/z-image/turbo"
  base_url: "https://api.wavespeed.ai/api/v3"
```

## Usage

### Basic usage (default 1024x1024):
```bash
./imgen "A beautiful landscape with mountains and lakes"
```

### Custom size:
```bash
./imgen "A cat astronaut" --width 512 --height 512
```

### Different output format:
```bash
./imgen "City at sunset" --format jpeg
```

### Custom output path:
```bash
# Save with custom filename
./imgen "A red apple" --output "apple.png"

# Save to specific directory
./imgen "Mountain landscape" --output "./images/mountain.png"

# Save with full path
./imgen "Ocean view" --output "/Users/username/pictures/ocean.jpg"
```

### All options:
```bash
./imgen --help
```

**Options:**
- `--prompt, -p`: Text description of the image (required, positional argument)
- `--width`: Image width in pixels (default: 1024)
- `--height`: Image height in pixels (default: 1024)
- `--format`: Output format - png, jpeg, webp (default: png)
- `--output, -o`: Output file path (default: output/image_TIMESTAMP.png)
- `--config, -c`: Configuration file path (default: config.yaml)

## Examples

```bash
# Generate a red apple (saves to output/ with timestamp)
./imgen "A red apple on a wooden table"

# Square image, smaller size
./imgen "Blue sky" --width 512 --height 512

# Wide image
./imgen "Panoramic view of mountains" --width 1920 --height 1080

# JPEG format with custom filename
./imgen "Ocean waves at sunset" --format jpeg --output "sunset.jpg"

# Save to specific directory
./imgen "Forest path" --output "./pictures/forest.png"
```

## Output

By default, images are saved in the `output/` directory with unique filenames:
```
output/image_20240131_153045.png
output/image_20240131_153046.png
```

You can specify a custom path using the `--output` parameter:
```
./my-image.png
./images/photo.jpg
/Users/username/pictures/image.webp
```

## Models

- **turbo** (default): `wavespeed-ai/z-image/turbo` - Faster and more cost-effective
- **base**: `wavespeed-ai/z-image/base` - Higher quality, more expensive

You can change the model in your `config.yaml` file.

## Troubleshooting

**"Failed to load configuration"**
- Make sure `config.yaml` exists in the current directory
- Copy `config.example.yaml` as a template: `cp config.example.yaml config.yaml`
- Add your WaveSpeed API key to `config.yaml`

**"API request failed with status 401"**
- Your API key is invalid or expired
- Check your API key in `config.yaml`

**"timeout waiting for image generation"**
- The API is taking too long to respond
- Try again later or contact WaveSpeed support

## Requirements

- Go 1.21 or higher
- WaveSpeed API key (get one at https://wavespeed.ai)

## License

MIT

---

## MCP Server Integration

This project also includes an **MCP (Model Context Protocol) server** that allows you to generate images directly from Claude Desktop.

### Setup MCP Server

1. Build the MCP server:
```bash
go build -o mcp-server ./cmd/mcp-server
```

2. Configure Claude Desktop (`~/Library/Application Support/Claude/claude_desktop_config.json`):
```json
{
  "mcpServers": {
    "image-generator": {
      "command": "/absolute/path/to/project/mcp-server",
      "args": ["/absolute/path/to/project/config.yaml"]
    }
  }
}
```

3. Restart Claude Desktop

For detailed instructions, see [MCP.md](MCP.md)

### Usage with Claude

Once configured, you can ask Claude directly:

```
Generate an image of a sunset over the ocean
Create a 1920x1080 wallpaper of mountains
Make a JPEG of a red car and save it as car.jpg
```
