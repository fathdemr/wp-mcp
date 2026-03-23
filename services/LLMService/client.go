package LLMService

import (
	"context"

	"google.golang.org/genai"
)

func (s *LLMService) CreateClient(ctx context.Context, apiKey string) (*genai.Client, error) {

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	return client, err
}
