
package main

import (
	"testing"
	"time"

	"ai-usage-tracker/models"
)

func TestCalculateSummary(t *testing.T) {
	events := []models.Event{
		{
			DeveloperID: "dev-123",
			Tool:        "copilot",
			Quantity:    100,
			CostUSD:     10,
			Timestamp:   time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC),
		},
		{
			DeveloperID: "dev-123",
			Tool:        "bedrock",
			Quantity:    200,
			CostUSD:     20,
			Timestamp:   time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC),
		},
	}

	summary := calculateSummary("dev-123", "2026-12", events)

	if summary.TotalEvents != 2 {
		t.Errorf("esperava 2 eventos, recebeu %d", summary.TotalEvents)
	}

	if summary.TotalCostUSD != 30 {
		t.Errorf("esperava custo 30, recebeu %f", summary.TotalCostUSD)
	}

	if summary.EventsByTool["copilot"].TotalQuantity != 100 {
		t.Error("quantidade de copilot incorreta")
	}

	if summary.EventsByTool["bedrock"].TotalCostUSD != 20 {
		t.Error("custo de bedrock incorreto")
	}

	expectedDate := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

	if summary.LastActivity == nil || !summary.LastActivity.Equal(expectedDate) {
		t.Error("última atividade incorreta")
	}
}
