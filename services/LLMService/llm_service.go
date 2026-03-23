package LLMService

import (
	"google.golang.org/genai"
)

type LLMService struct {
	Client *genai.Client
	model  string
}

func New() *LLMService {
	return &LLMService{
		model:  "gemini-2.5-flash",
		Client: &genai.Client{},
	}
}

func (s *LLMService) UseClient(client *genai.Client) {
	s.Client = client
}
