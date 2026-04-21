package main

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/ryokusnadi/youtube-to-notion-summarizer/internal/notion"
	"github.com/ryokusnadi/youtube-to-notion-summarizer/internal/summarizer"
	"github.com/ryokusnadi/youtube-to-notion-summarizer/internal/youtube"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		return fmt.Errorf("usage: %s <youtube-url>", os.Args[0])
	}
	videoURL := os.Args[1]

	if err := requireEnv("ANTHROPIC_API_KEY", "NOTION_API_KEY", "NOTION_DATABASE_ID"); err != nil {
		return err
	}
	databaseID := os.Getenv("NOTION_DATABASE_ID")

	fmt.Println("Fetching transcript...")
	info, err := youtube.FetchTranscript(videoURL)
	if err != nil {
		return fmt.Errorf("fetching transcript: %w", err)
	}
	fmt.Printf("Video: %s\n", info.Title)

	fmt.Println("Summarizing with Claude...")
	claudeClient := summarizer.NewClient()
	summary, err := summarizer.Summarize(context.Background(), claudeClient, info)
	if err != nil {
		return fmt.Errorf("summarizing: %w", err)
	}

	fmt.Println("Creating Notion page...")
	notionClient := notion.NewClient()
	pageURL, err := notion.CreateSummaryPage(context.Background(), notionClient, databaseID, videoURL, summary)
	if err != nil {
		return fmt.Errorf("creating Notion page: %w", err)
	}

	fmt.Printf("Done! Notion page created: %s\n", pageURL)
	return nil
}

func requireEnv(keys ...string) error {
	for _, k := range keys {
		if os.Getenv(k) == "" {
			return fmt.Errorf("environment variable %s is not set", k)
		}
	}
	return nil
}
