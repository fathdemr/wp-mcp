package LLMService

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"wp-cmp/models"

	"google.golang.org/genai"
)

func (s *LLMService) Parse(ctx context.Context, message string) (*models.ParseResult, error) {

	parts := []*genai.Part{
		{Text: `KURALLAR:
			- Tarih formatı: YYYY-MM-DD
			- Saat formatı: HH:MM (24 saat)
			- Türkçe tarih ifadelerini parse et (bugün, yarın, pazartesi, vb.)
			- Belirsiz bilgiler için null döndür
			- Confidence score 0-1 arası olsun

			Sadece JSON formatında yanıt ver:
		{
			"date": "2025-03-25",
			"time": "14:00",
			"doctor": "Dr. Ayşe",
			"patient_name": "",
			"notes": "kontrol randevusu",
			"confidence": 0.95,
			"needs_confirmation": false
		}`},
		{Text: message},
	}
	contents := []*genai.Content{{Parts: parts}}

	temp := float32(0.3)
	result, err := s.Client.Models.GenerateContent(ctx, s.model, contents, &genai.GenerateContentConfig{
		MaxOutputTokens:  3000,
		Temperature:      &temp,
		ResponseMIMEType: "application/json",
	})
	if err != nil {
		return &models.ParseResult{}, err
	}

	if len(result.Candidates) == 0 {
		return &models.ParseResult{}, fmt.Errorf("no candidates returned")
	}

	var aiResult struct {
		Date             string  `json:"date"`
		Time             string  `json:"time"`
		PatientName      string  `json:"patient_name"`
		Notes            string  `json:"notes"`
		Confidence       float64 `json:"confidence"`
		NeedConfirmation bool    `json:"needs_confirmation"`
	}

	content := result.Candidates[0].Content.Parts[0].Text
	if err := json.Unmarshal([]byte(content), &aiResult); err != nil {
		return nil, fmt.Errorf("JSON parse error: %w", err)
	}

	appointmentDate, err := s.parseDate(aiResult.Date)
	if err != nil {
		return &models.ParseResult{
			Confidence: 0.1,
			Errors:     []string{"Tarih parse edilemedi"},
		}, nil
	}

	appointment := &models.Appointment{
		Date:        appointmentDate,
		Time:        aiResult.Time,
		PatientName: aiResult.PatientName,
		Status:      models.StatusPending,
		Notes:       aiResult.Notes,
		RawMessage:  message,
		Confidence:  aiResult.Confidence,
	}

	return &models.ParseResult{
		Appointment:       appointment,
		Confidence:        aiResult.Confidence,
		NeedsConfirmation: aiResult.NeedConfirmation,
	}, nil
}

func (s *LLMService) parseDate(dateStr string) (time.Time, error) {
	// Önce standart format dene
	layouts := []string{
		"2006-01-02",
		"02.01.2006",
		"02/01/2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unsupported date format: %s", dateStr)
}
