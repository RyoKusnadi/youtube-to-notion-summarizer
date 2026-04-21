package youtube

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

type VideoInfo struct {
	Title      string
	VideoID    string
	Transcript string
}

type playerResponse struct {
	VideoDetails struct {
		Title string `json:"title"`
	} `json:"videoDetails"`
	Captions struct {
		PlayerCaptionsTracklistRenderer struct {
			CaptionTracks []struct {
				BaseURL      string `json:"baseUrl"`
				LanguageCode string `json:"languageCode"`
				Kind         string `json:"kind"`
			} `json:"captionTracks"`
		} `json:"playerCaptionsTracklistRenderer"`
	} `json:"captions"`
}

type transcriptXML struct {
	Texts []struct {
		Start    string `xml:"start,attr"`
		Duration string `xml:"dur,attr"`
		Text     string `xml:",chardata"`
	} `xml:"text"`
}

var tagStripper = regexp.MustCompile(`<[^>]+>`)

func FetchTranscript(videoURL string) (*VideoInfo, error) {
	videoID, err := extractVideoID(videoURL)
	if err != nil {
		return nil, err
	}

	body, err := fetchPageHTML("https://www.youtube.com/watch?v=" + videoID)
	if err != nil {
		return nil, fmt.Errorf("fetching video page: %w", err)
	}

	pr, err := extractPlayerResponse(body)
	if err != nil {
		return nil, fmt.Errorf("extracting player response: %w", err)
	}

	title, err := extractVideoTitle(pr)
	if err != nil {
		return nil, err
	}

	captionURL, err := extractCaptionURL(pr)
	if err != nil {
		return nil, err
	}

	transcript, err := fetchAndParseXMLTranscript(captionURL)
	if err != nil {
		return nil, fmt.Errorf("fetching transcript: %w", err)
	}

	return &VideoInfo{
		Title:      title,
		VideoID:    videoID,
		Transcript: transcript,
	}, nil
}

func extractVideoID(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	id := u.Query().Get("v")
	if id == "" {
		return "", fmt.Errorf("no video ID found in URL: %s", rawURL)
	}
	return id, nil
}

func fetchPageHTML(pageURL string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func extractPlayerResponse(body []byte) (*playerResponse, error) {
	needle := []byte("ytInitialPlayerResponse")
	idx := strings.Index(string(body), "ytInitialPlayerResponse")
	if idx == -1 {
		return nil, fmt.Errorf("ytInitialPlayerResponse not found in page")
	}

	// Find the opening brace after the needle
	rest := body[idx+len(needle):]
	braceIdx := strings.Index(string(rest), "{")
	if braceIdx == -1 {
		return nil, fmt.Errorf("no JSON object found after ytInitialPlayerResponse")
	}

	jsonStart := rest[braceIdx:]
	dec := json.NewDecoder(strings.NewReader(string(jsonStart)))

	var pr playerResponse
	if err := dec.Decode(&pr); err != nil {
		return nil, fmt.Errorf("decoding player response JSON: %w", err)
	}
	return &pr, nil
}

func extractVideoTitle(pr *playerResponse) (string, error) {
	if pr.VideoDetails.Title == "" {
		return "", fmt.Errorf("video title not found in player response")
	}
	return pr.VideoDetails.Title, nil
}

func extractCaptionURL(pr *playerResponse) (string, error) {
	tracks := pr.Captions.PlayerCaptionsTracklistRenderer.CaptionTracks
	if len(tracks) == 0 {
		return "", fmt.Errorf("no captions available for this video")
	}

	// Prefer manual (non-ASR) English track
	for _, t := range tracks {
		if t.Kind != "asr" && strings.HasPrefix(t.LanguageCode, "en") {
			return t.BaseURL, nil
		}
	}
	// Fallback: any English track
	for _, t := range tracks {
		if strings.HasPrefix(t.LanguageCode, "en") {
			return t.BaseURL, nil
		}
	}
	// Final fallback: first available track
	return tracks[0].BaseURL, nil
}

func fetchAndParseXMLTranscript(captionURL string) (string, error) {
	body, err := fetchPageHTML(captionURL)
	if err != nil {
		return "", err
	}

	var tx transcriptXML
	if err := xml.Unmarshal(body, &tx); err != nil {
		// Fall back to stripping tags manually if XML parse fails
		cleaned := tagStripper.ReplaceAllString(string(body), " ")
		cleaned = html.UnescapeString(cleaned)
		return strings.Join(strings.Fields(cleaned), " "), nil
	}

	var parts []string
	for _, seg := range tx.Texts {
		text := html.UnescapeString(seg.Text)
		text = strings.TrimSpace(text)
		if text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " "), nil
}
