package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type part struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

func textPart(text string) part {
	return part{Type: "text", Text: text}
}

func imagePart(jpeg []byte) part {
	return part{Type: "image_url", ImageURL: &imageURL{URL: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpeg)}}
}

type model interface {
	ask(ctx context.Context, system string, content []part, output any) error
}

type chatModel struct {
	client   *http.Client
	endpoint string
	key      string
	name     string
}

func (m chatModel) ask(ctx context.Context, system string, content []part, output any) error {
	type message struct {
		Role    string `json:"role"`
		Content any    `json:"content"`
	}
	body, err := json.Marshal(struct {
		Model          string            `json:"model"`
		Messages       []message         `json:"messages"`
		ResponseFormat map[string]string `json:"response_format"`
	}{
		Model:          m.name,
		Messages:       []message{{"system", system}, {"user", content}},
		ResponseFormat: map[string]string{"type": "json_object"},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if m.key != "" {
		req.Header.Set("Authorization", "Bearer "+m.key)
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("model %s: HTTP %s", m.name, resp.Status)
	}
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
				Refusal string `json:"refusal"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&result); err != nil {
		return fmt.Errorf("model %s response: %w", m.name, err)
	}
	if len(result.Choices) != 1 || result.Choices[0].Message.Refusal != "" {
		return fmt.Errorf("model %s returned no usable answer", m.name)
	}
	if err := decode(strings.NewReader(result.Choices[0].Message.Content), output); err != nil {
		return fmt.Errorf("model %s returned invalid decision JSON: %w", m.name, err)
	}
	return nil
}
