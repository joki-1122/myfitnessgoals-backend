package dtos

import (
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

type WebhookEventDto struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Category    string    `json:"category"`
	ProcessedAt time.Time `json:"processed_at"`
}

type WebhookEventTypeCountDto struct {
	Type     string `json:"type"`
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

type WebhookStatsDto struct {
	TotalProcessed int64                      `json:"total_processed"`
	ByType         []WebhookEventTypeCountDto `json:"by_type"`
}

func ToWebhookEventDto(e entities.WebhookEvent) WebhookEventDto {
	return WebhookEventDto{
		ID:          e.ID,
		Type:        e.Type,
		Category:    e.Category(),
		ProcessedAt: e.ProcessedAt,
	}
}

func ToWebhookEventDtos(events []entities.WebhookEvent) []WebhookEventDto {
	result := make([]WebhookEventDto, len(events))
	for i, e := range events {
		result[i] = ToWebhookEventDto(e)
	}
	return result
}

func ToWebhookStatsDto(counts []repositories.WebhookEventTypeCount) WebhookStatsDto {
	var total int64
	byType := make([]WebhookEventTypeCountDto, len(counts))
	for i, c := range counts {
		total += c.Count
		byType[i] = WebhookEventTypeCountDto{
			Type:     c.Type,
			Category: entities.WebhookEventCategory(c.Type),
			Count:    c.Count,
		}
	}
	return WebhookStatsDto{
		TotalProcessed: total,
		ByType:         byType,
	}
}
