// Ollama exposes this api POST http://localhost:11434/api/generate

package ollama

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const endpoint = "http://localhost:11434/api/generate"

type GenerateRequest struct {
	Model  string      `json:"model"`
	Prompt string      `json:"prompt"`
	Stream bool        `json:"stream"`
	Format interface{} `json:"format,omitempty"`
}

type GenerateResponse struct {
	Response string `json:"response"`
}

func Generate(prompt string) (string, error) {
	reqBody := GenerateRequest{
		Model:  "qwen3:32b",
		Prompt: prompt,
		Stream: false,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(
		endpoint,
		"application/json",
		bytes.NewBuffer(body),
	)

	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result GenerateResponse

	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("unmarshal: %w", err)
	}

	return result.Response, nil
}

func GenerateStructured(
	prompt string,
	schema interface{},
) ([]byte, error) {

	reqBody := GenerateRequest{
		Model:  "qwen3:32b",
		Prompt: prompt,
		Stream: false,
		Format: schema,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(
		endpoint,
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GenerateResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return []byte(result.Response), nil
}
