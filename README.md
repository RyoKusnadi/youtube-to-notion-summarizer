# YouTube to Notion Summarizer

A CLI tool that fetches a YouTube video transcript, summarizes it using Claude AI, and posts the structured summary as a page in your Notion database.

## How It Works

```
YouTube URL
    ↓
Fetch video page HTML (no API key needed)
    ↓
Extract transcript from ytInitialPlayerResponse
    ↓
Send transcript to Claude (claude-sonnet-4-6)
    ↓
Parse structured summary (Overview, Key Takeaways, Code Samples)
    ↓
Create page in Notion database
```

1. **Transcript fetching** — The tool scrapes the YouTube video page directly (no YouTube API key required). It extracts the auto-generated or manual captions from the page's embedded JSON, preferring manual English captions when available.

2. **Summarization** — The transcript is sent to Claude (`claude-sonnet-4-6`) with a structured prompt. Claude returns:
   - A 2–3 sentence overview
   - 5–10 key takeaways
   - Notable code samples or examples (if any)

3. **Notion page creation** — The summary is posted as a new page in your Notion database with:
   - **Name** property: `[Video Title] — Summary`
   - **URL** property: the original YouTube link
   - **Date** property: today's date
   - Page body with clearly separated sections

---

## Prerequisites

- Go 1.24+
- An Anthropic account
- A Notion account with an integration set up

---

## Getting the API Keys

### 1. Anthropic API Key (`ANTHROPIC_API_KEY`)

1. Go to [console.anthropic.com](https://console.anthropic.com)
2. Sign up or log in
3. Navigate to **API Keys** in the left sidebar
4. Click **Create Key**, give it a name, and copy the value (starts with `sk-ant-`)
5. Note: Anthropic offers free credits for new accounts. After that, usage is pay-as-you-go. Summarizing one video costs roughly $0.01–$0.05 depending on transcript length.

### 2. Notion API Key (`NOTION_API_KEY`)

You need to create a **Notion Integration**:

1. Go to [notion.so/my-integrations](https://www.notion.so/my-integrations)
2. Click **New integration**
3. Give it a name (e.g. `yt-summarizer`), select your workspace, and click **Submit**
4. Copy the **Internal Integration Token** (starts with `secret_`)

Then **connect the integration to your database**:

1. Open the Notion database where you want summaries to appear
2. Click the `···` menu (top right) → **Add connections**
3. Search for your integration name and click **Confirm**

Without this step, the API will return a 404 even with a valid token.

### 3. Notion Database ID (`NOTION_DATABASE_ID`)

1. Open your Notion database in the browser
2. Look at the URL — it looks like:
   ```
   https://www.notion.so/yourworkspace/83b84e6c4e2a41f9b1234567890abcde?v=...
   ```
3. The 32-character hex string between the last `/` and the `?` is your database ID:
   ```
   83b84e6c4e2a41f9b1234567890abcde
   ```

---

## Notion Database Setup

Your database must have these three properties (exact names, exact types):

| Property name | Type  |
|---------------|-------|
| `Name`        | Title |
| `URL`         | URL   |
| `Date`        | Date  |

To add a property: open the database → click `+` at the end of the column headers → choose the type.

---

## Installation & Setup

```bash
# Clone or navigate to the project
cd youtube-to-notion-summarizer

# Copy the example env file
cp .env.example .env

# Fill in your keys
nano .env   # or open in any editor
```

Your `.env` file should look like:
```
ANTHROPIC_API_KEY=sk-ant-api03-...
NOTION_API_KEY=secret_abc123...
NOTION_DATABASE_ID=83b84e6c4e2a41f9b1234567890abcde
```

```bash
# Build the binary
go build -o yt-to-notion .
```

---

## Usage

```bash
./yt-to-notion "<youtube-url>"
```

Example:
```bash
./yt-to-notion "https://www.youtube.com/watch?v=mZzhfPle9QU"
```

Expected output:
```
Fetching transcript...
Video: How to Build an AI Agent in 10 Minutes
Summarizing with Claude...
Creating Notion page...
Done! Notion page created: https://www.notion.so/83b84e6c4e2a41f9...
```

---

## Limitations

- Videos without captions (auto-generated or manual) cannot be summarized. The tool will report an error.
- Very long videos may produce large transcripts. Claude's 200k context window handles most cases, but extremely long videos (3+ hours) may need transcript truncation in a future update.
- YouTube occasionally changes its internal page structure. If transcript fetching breaks, it's likely due to a YouTube-side change in how `ytInitialPlayerResponse` is embedded.

---

## Project Structure

```
youtube-to-notion-summarizer/
├── main.go                        # CLI entry point
├── internal/
│   ├── youtube/transcript.go      # Transcript scraping
│   ├── summarizer/claude.go       # Claude API summarization
│   └── notion/client.go           # Notion page creation
├── .env.example                   # Environment variable template
└── go.mod
```
