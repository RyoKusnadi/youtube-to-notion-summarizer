package notion

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jomei/notionapi"
	"github.com/ryokusnadi/youtube-to-notion-summarizer/internal/summarizer"
)

func NewClient() *notionapi.Client {
	key := os.Getenv("NOTION_API_KEY")
	if key == "" {
		panic("NOTION_API_KEY is not set")
	}
	return notionapi.NewClient(notionapi.Token(key))
}

func CreateSummaryPage(ctx context.Context, client *notionapi.Client, databaseID, videoURL string, s *summarizer.Summary) (string, error) {
	req := &notionapi.PageCreateRequest{
		Parent: notionapi.Parent{
			Type:       notionapi.ParentTypeDatabaseID,
			DatabaseID: notionapi.DatabaseID(databaseID),
		},
		Properties: buildProperties(videoURL, s),
		Children:   buildBlocks(videoURL, s),
	}

	page, err := client.Page.Create(ctx, req)
	if err != nil {
		return "", fmt.Errorf("creating Notion page: %w", err)
	}

	pageURL := "https://www.notion.so/" + strings.ReplaceAll(string(page.ID), "-", "")
	return pageURL, nil
}

func buildProperties(videoURL string, s *summarizer.Summary) notionapi.Properties {
	now := notionapi.Date(time.Now())
	return notionapi.Properties{
		"Name": notionapi.TitleProperty{
			Title: richText(s.VideoTitle + " — Summary"),
		},
		"URL": notionapi.URLProperty{
			URL: videoURL,
		},
		"Date": notionapi.DateProperty{
			Date: &notionapi.DateObject{
				Start: &now,
			},
		},
	}
}

func buildBlocks(videoURL string, s *summarizer.Summary) []notionapi.Block {
	var blocks []notionapi.Block

	blocks = append(blocks, heading1("Summary"))
	blocks = append(blocks, paragraph(s.Overview))

	blocks = append(blocks, heading2("Key Takeaways"))
	for _, t := range s.KeyTakeaways {
		blocks = append(blocks, bullet(t))
	}

	if len(s.CodeSamples) > 0 {
		blocks = append(blocks, heading2("Notable Examples / Code Samples"))
		for _, cs := range s.CodeSamples {
			blocks = append(blocks, codeBlock(cs.Code, cs.Language, cs.Label))
		}
	}

	blocks = append(blocks, heading2("Source"))
	blocks = append(blocks, paragraphLink(videoURL, videoURL))

	return blocks
}

func richText(content string) []notionapi.RichText {
	return []notionapi.RichText{
		{
			Type: "text",
			Text: &notionapi.Text{Content: content},
		},
	}
}

func richTextLink(content, url string) []notionapi.RichText {
	return []notionapi.RichText{
		{
			Type: "text",
			Text: &notionapi.Text{
				Content: content,
				Link:    &notionapi.Link{Url: url},
			},
		},
	}
}

func heading1(text string) *notionapi.Heading1Block {
	return &notionapi.Heading1Block{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeHeading1,
		},
		Heading1: notionapi.Heading{
			RichText: richText(text),
		},
	}
}

func heading2(text string) *notionapi.Heading2Block {
	return &notionapi.Heading2Block{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeHeading2,
		},
		Heading2: notionapi.Heading{
			RichText: richText(text),
		},
	}
}

func paragraph(text string) *notionapi.ParagraphBlock {
	return &notionapi.ParagraphBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeParagraph,
		},
		Paragraph: notionapi.Paragraph{
			RichText: richText(text),
		},
	}
}

func paragraphLink(content, url string) *notionapi.ParagraphBlock {
	return &notionapi.ParagraphBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeParagraph,
		},
		Paragraph: notionapi.Paragraph{
			RichText: richTextLink(content, url),
		},
	}
}

func bullet(text string) *notionapi.BulletedListItemBlock {
	return &notionapi.BulletedListItemBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeBulletedListItem,
		},
		BulletedListItem: notionapi.ListItem{
			RichText: richText(text),
		},
	}
}

func codeBlock(code, language, caption string) *notionapi.CodeBlock {
	lang := mapLanguage(language)
	return &notionapi.CodeBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeCode,
		},
		Code: notionapi.Code{
			RichText: richText(code),
			Language: lang,
			Caption:  richText(caption),
		},
	}
}

// mapLanguage normalizes language names to Notion-accepted values.
func mapLanguage(lang string) string {
	switch strings.ToLower(lang) {
	case "python", "py":
		return "python"
	case "javascript", "js":
		return "javascript"
	case "typescript", "ts":
		return "typescript"
	case "go", "golang":
		return "go"
	case "bash", "shell", "sh":
		return "bash"
	case "sql":
		return "sql"
	case "json":
		return "json"
	case "yaml", "yml":
		return "yaml"
	case "java":
		return "java"
	case "c", "c++", "cpp":
		return "c++"
	case "rust":
		return "rust"
	case "ruby", "rb":
		return "ruby"
	default:
		return "plain text"
	}
}
