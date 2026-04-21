package summarizer

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/ryokusnadi/youtube-to-notion-summarizer/internal/youtube"
)

type Summary struct {
	VideoTitle   string
	Overview     string
	KeyTakeaways []string
	CodeSamples  []CodeSample
}

type CodeSample struct {
	Label    string
	Code     string
	Language string
}

func NewClient() *anthropic.Client {
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		panic("ANTHROPIC_API_KEY is not set")
	}
	client := anthropic.NewClient()
	return &client
}

func Summarize(ctx context.Context, client *anthropic.Client, info *youtube.VideoInfo) (*Summary, error) {
	msg, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_6,
		MaxTokens: 4096,
		System: []anthropic.TextBlockParam{
			{
				Text:         buildSystemPrompt(),
				CacheControl: anthropic.NewCacheControlEphemeralParam(),
			},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(buildUserPrompt(info))),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("calling Claude API: %w", err)
	}

	if len(msg.Content) == 0 {
		return nil, fmt.Errorf("empty response from Claude")
	}

	rawText := msg.Content[0].Text
	summary, err := parseResponse(rawText)
	if err != nil {
		return nil, fmt.Errorf("parsing Claude response: %w", err)
	}
	summary.VideoTitle = info.Title
	return summary, nil
}

func buildSystemPrompt() string {
	return `You are an expert technical content summarizer. Your task is to read YouTube video transcripts and produce structured, insightful summaries that capture the most important ideas, practical notes, and any code or examples mentioned.

When given a transcript, you MUST respond using EXACTLY the following delimited format — no deviations, no extra text outside the delimiters:

###OVERVIEW###
Write a clear 2-3 sentence overview of what the video covers, its main thesis, and why it matters.
###END_OVERVIEW###

###TAKEAWAYS###
- Write each key takeaway as a single concise bullet point starting with "- "
- Include 5 to 10 of the most important, actionable, or insightful points
- Each point should stand alone and be specific, not generic
- Focus on insights that would be valuable to someone who did not watch the video
###END_TAKEAWAYS###

###CODE_SAMPLES###
If the transcript contains any notable code snippets, commands, algorithms, formulas, or concrete examples with technical detail, include them here. For each one, use this exact format:

<SAMPLE>
LABEL: A short descriptive label for this example
LANGUAGE: The programming language or format (e.g. python, javascript, bash, sql, pseudocode, plain text)
CODE:
The actual code or example text here, preserved exactly as described or implied in the transcript
</SAMPLE>

If there are no notable code samples or technical examples, output only the opening and closing delimiters with nothing inside:
###CODE_SAMPLES###
###END_CODE_SAMPLES###

Rules:
- Do not add any commentary, introduction, or conclusion outside these delimiters
- Do not use markdown headers or formatting inside the delimited sections
- Keep each takeaway to one sentence maximum
- If uncertain about code syntax, use pseudocode and note it in the LANGUAGE field
###END_CODE_SAMPLES###`
}

func buildUserPrompt(info *youtube.VideoInfo) string {
	return fmt.Sprintf("Summarize the following YouTube video.\n\nTitle: %s\n\nTranscript:\n%s", info.Title, info.Transcript)
}

func parseResponse(raw string) (*Summary, error) {
	overview, err := extractSection(raw, "###OVERVIEW###", "###END_OVERVIEW###")
	if err != nil {
		return nil, fmt.Errorf("missing OVERVIEW section: %w", err)
	}

	takeawaysRaw, err := extractSection(raw, "###TAKEAWAYS###", "###END_TAKEAWAYS###")
	if err != nil {
		return nil, fmt.Errorf("missing TAKEAWAYS section: %w", err)
	}

	codeSamplesRaw, _ := extractSection(raw, "###CODE_SAMPLES###", "###END_CODE_SAMPLES###")

	takeaways := parseTakeaways(takeawaysRaw)
	codeSamples := parseCodeSamples(codeSamplesRaw)

	return &Summary{
		Overview:     strings.TrimSpace(overview),
		KeyTakeaways: takeaways,
		CodeSamples:  codeSamples,
	}, nil
}

func extractSection(text, start, end string) (string, error) {
	startIdx := strings.Index(text, start)
	if startIdx == -1 {
		return "", fmt.Errorf("start delimiter %q not found", start)
	}
	afterStart := text[startIdx+len(start):]
	endIdx := strings.Index(afterStart, end)
	if endIdx == -1 {
		return "", fmt.Errorf("end delimiter %q not found", end)
	}
	return strings.TrimSpace(afterStart[:endIdx]), nil
}

func parseTakeaways(raw string) []string {
	var takeaways []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "- ") {
			text := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			if text != "" {
				takeaways = append(takeaways, text)
			}
		}
	}
	return takeaways
}

func parseCodeSamples(raw string) []CodeSample {
	if raw == "" {
		return nil
	}

	var samples []CodeSample
	parts := strings.Split(raw, "<SAMPLE>")
	for _, part := range parts[1:] { // skip content before first <SAMPLE>
		endIdx := strings.Index(part, "</SAMPLE>")
		if endIdx != -1 {
			part = part[:endIdx]
		}
		part = strings.TrimSpace(part)

		label := extractField(part, "LABEL:")
		language := extractField(part, "LANGUAGE:")
		code := extractCodeField(part)

		if label != "" && code != "" {
			if language == "" || strings.EqualFold(language, "none") {
				language = "plain text"
			}
			samples = append(samples, CodeSample{
				Label:    label,
				Code:     code,
				Language: language,
			})
		}
	}
	return samples
}

func extractField(text, field string) string {
	idx := strings.Index(text, field)
	if idx == -1 {
		return ""
	}
	rest := text[idx+len(field):]
	end := strings.IndexByte(rest, '\n')
	if end == -1 {
		return strings.TrimSpace(rest)
	}
	return strings.TrimSpace(rest[:end])
}

func extractCodeField(text string) string {
	marker := "CODE:\n"
	idx := strings.Index(text, marker)
	if idx == -1 {
		marker = "CODE:"
		idx = strings.Index(text, marker)
		if idx == -1 {
			return ""
		}
	}
	return strings.TrimSpace(text[idx+len(marker):])
}
