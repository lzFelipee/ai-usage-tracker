package validators

import (
	"fmt"
	"time"

    "github.com/google/uuid"

	"ai-usage-tracker/models"
)

func ValidateEvent(event models.Event) []string {
	var errors []string

	if event.EventID == "" {
    errors = append(errors, "event_id é obrigatório")

    } else if _, err := uuid.Parse(event.EventID); err != nil {
    errors = append(errors, "event_id deve ser um UUID válido")
    }
	
	if event.DeveloperID == "" {
		errors = append(errors, "developer_id é obrigatório")
	}

	if event.Tool != "devin" &&
		event.Tool != "copilot" &&
		event.Tool != "bedrock" {
		errors = append(errors, "tool inválida")
	}

	if event.Quantity <= 0 {
		errors = append(errors, "quantity deve ser maior que zero")
	}

	if event.CostUSD < 0 {
		errors = append(errors, "cost_usd não pode ser negativo")
	}

	if event.Timestamp.IsZero() {
		errors = append(errors, "timestamp é obrigatório")
	} else if event.Timestamp.After(time.Now()) {
		errors = append(errors, "timestamp não pode estar no futuro")
	}

	if len(errors) > 0 {
		return errors
	}

	return nil
}

func FormatErrors(errors []string) string {
	return fmt.Sprintf("%v", errors)
}