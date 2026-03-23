package LLMService

import (
	"context"
	"fmt"
	"testing"
	"wp-cmp/config"
)

func TestParse(t *testing.T) {
	if err := config.InitConfigFile("../../"); err != nil {
		t.Fatal(err)
	}
	if err := config.InitDB(); err != nil {
		t.Fatal(err)
	}
	llmService := New()
	apiKey := config.Params.GetString("gemini.apiKey")
	client, err := llmService.CreateClient(context.Background(), apiKey)
	if err != nil {
		t.Fatal(err)
	}
	llmService.UseClient(client)
	result, err := llmService.Parse(context.Background(), "Perşembe günü saat akşam 8 de müsaitim o zaman görüşme sağlayabiliriz.")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(result)
}
