package elevenlabs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/matsubo/voice-memo-stt/internal/engine"
)

const defaultAPIBase = "https://api.elevenlabs.io"

// Name is the Engine name used in the `engine` setting.
const Name = "elevenlabs"

// Models are the Models POST /v1/speech-to-text accepts, recommended first, which
// makes the first one the default. Realtime Models (scribe_v3_live,
// scribe_v2_realtime) are left out because vmt uploads whole files. Prices are
// the self-serve batch list prices since 2026-11-17
// (https://elevenlabs.io/docs/changelog/2026/11/17). scribe_v1 is retired: since
// 2026-11-30 the API transcribes requests that name it with scribe_v3.
var Models = []engine.Model{
	{ID: "scribe_v3", PricePerHour: 0.20},
	{ID: "scribe_v2", PricePerHour: 0.20},
	{ID: "scribe_v2_medical", PricePerHour: 0.20},
}

// Client is an ElevenLabs Speech-to-Text client implementing engine.Engine.
type Client struct {
	apiKey  string
	model   engine.Model
	baseURL string
	http    *http.Client
}

// Option is a functional option for Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL (useful for testing).
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = u }
}

// New creates an ElevenLabs client that transcribes with model.
func New(apiKey string, model engine.Model, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		model:   model,
		baseURL: defaultAPIBase,
		http:    &http.Client{},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Name returns the engine identifier.
func (c *Client) Name() string { return Name }

// Model returns the Model this client transcribes with.
func (c *Client) Model() engine.Model { return c.model }

// typeSpacing marks an apiWord that is the whitespace between two words. Languages
// written without spaces, such as Japanese, get none.
const typeSpacing = "spacing"

type apiWord struct {
	Type      string  `json:"type"` // word, spacing or audio_event
	SpeakerID string  `json:"speaker_id"`
	Text      string  `json:"text"`
	Start     float64 `json:"start"`
}

type apiResponse struct {
	Words []apiWord `json:"words"`
}

// Transcribe uploads the audio file to ElevenLabs and returns transcription segments.
func (c *Client) Transcribe(ctx context.Context, audioPath string, opts engine.TranscribeOptions) (*engine.TranscribeResult, error) {
	f, err := os.Open(audioPath)
	if err != nil {
		return nil, fmt.Errorf("open audio: %w", err)
	}
	defer f.Close()

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("model_id", c.model.ID)
	if opts.LanguageCode != "" {
		_ = w.WriteField("language_code", opts.LanguageCode)
	}
	if opts.Diarize {
		_ = w.WriteField("diarize", "true")
	}
	part, err := w.CreateFormFile("file", filepath.Base(audioPath))
	if err != nil {
		return nil, fmt.Errorf("create form file: %w", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, fmt.Errorf("copy audio: %w", err)
	}
	w.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/speech-to-text", &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("xi-api-key", c.apiKey)
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("elevenlabs request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("elevenlabs API %d: %s", resp.StatusCode, b)
	}

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return parseWords(apiResp.Words, opts.Diarize), nil
}

// parseWords groups consecutive words into segments. When diarize is true, a new
// segment starts whenever the speaker changes. When diarize is false, all words
// are merged into a single segment with no Speaker set.
//
// Texts are joined as they are: the API sends the whitespace as spacing entries.
func parseWords(words []apiWord, diarize bool) *engine.TranscribeResult {
	var segments []engine.Segment
	var text strings.Builder // of the last segment
	endSegment := func() {
		if n := len(segments); n > 0 {
			segments[n-1].Text = strings.TrimSpace(text.String())
		}
		text.Reset()
	}

	for _, w := range words {
		newSegment := len(segments) == 0 || (diarize && *segments[len(segments)-1].Speaker != w.SpeakerID)
		// Spacing never opens a segment: between two speakers it is trimmed.
		if newSegment && w.Type != typeSpacing {
			endSegment()
			seg := engine.Segment{Time: formatTime(w.Start)}
			if diarize {
				speaker := w.SpeakerID // not &w.SpeakerID, which would heap-allocate every word
				seg.Speaker = &speaker
			}
			segments = append(segments, seg)
		}
		text.WriteString(w.Text)
	}
	endSegment()
	return &engine.TranscribeResult{Segments: segments}
}

// formatTime converts a float64 seconds value to "MM:SS" format.
func formatTime(seconds float64) string {
	total := int(seconds)
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}
