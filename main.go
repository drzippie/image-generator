package main

import (
	"fmt"
	"os"

	"image-generator/internal/api"
	"image-generator/internal/config"
	"image-generator/internal/downloader"

	"github.com/spf13/cobra"
)

var (
	configFile string
	width      int
	height     int
	format     string
	output     string
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "imgen [prompt]",
		Short: "Generate images using WaveSpeed.ai API",
		Long:  `A CLI tool to generate images using the WaveSpeed.ai API. Uses the wavespeed-ai/z-image/turbo model by default.`,
		Args:  cobra.MinimumNArgs(1),
		Run:   run,
	}

	rootCmd.Flags().StringVarP(&configFile, "config", "c", "config.yaml", "Configuration file path")
	rootCmd.Flags().IntVar(&width, "width", 1024, "Image width in pixels")
	rootCmd.Flags().IntVar(&height, "height", 1024, "Image height in pixels")
	rootCmd.Flags().StringVar(&format, "format", "png", "Output format (png, jpeg, webp)")
	rootCmd.Flags().StringVarP(&output, "output", "o", "", "Output file path (e.g., /path/to/image.png or my-image.jpg)")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) {
	// Get prompt from arguments
	prompt := args[0]

	// Load configuration
	cfg, err := config.Load(configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		fmt.Fprintln(os.Stderr, "\nPlease create a config.yaml file with your WaveSpeed API key.")
		fmt.Fprintln(os.Stderr, "You can copy config.example.yaml as a template:")
		fmt.Fprintln(os.Stderr, "  cp config.example.yaml config.yaml")
		os.Exit(1)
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

	// Show progress
	fmt.Printf("Generating image: %s\n", prompt)
	fmt.Printf("Size: %dx%d, Format: %s\n", width, height, format)
	fmt.Println("Processing...")

	// Generate image
	imageURL, err := client.Generate(req)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to generate image: %v\n", err)
		os.Exit(1)
	}

	// Download image
	fmt.Println("Downloading image...")
	dl := downloader.New("output")
	filepath, err := dl.Download(imageURL, format, output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to download image: %v\n", err)
		os.Exit(1)
	}

	// Success
	fmt.Println()
	fmt.Printf("✓ Image saved to: %s\n", filepath)
}
