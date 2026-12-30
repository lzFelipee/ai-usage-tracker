package validators

import (
	"testing"
	"time"

	"ai-usage-tracker/models"
)

func TestValidateEvent(t *testing.T) {
	validEvent := models.Event{
		EventID:     "550e8400-e29b-41d4-a716-446655440000",
		DeveloperID: "dev-123",
		Tool:        "copilot",
		Quantity:    10,
		CostUSD:     5.50,
		Timestamp:   time.Now().Add(-time.Hour),
	}

	errors := ValidateEvent(validEvent)

	if len(errors) > 0 {
		t.Errorf("Esperava evento válido, mas recebeu erros: %v", errors)
	}
}

func TestValidateEventInvalidQuantity(t *testing.T) {
	event := models.Event{
		EventID:     "550e8400-e29b-41d4-a716-446655440000",
		DeveloperID: "dev-123",
		Tool:        "copilot",
		Quantity:    -10,
		CostUSD:     5.50,
		Timestamp:   time.Now(),
	}

	errors := ValidateEvent(event)

	if len(errors) == 0 {
		t.Error("Esperava erro para quantity negativa")
	}
}