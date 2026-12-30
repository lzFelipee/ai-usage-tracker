
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ai-usage-tracker/database"
	"ai-usage-tracker/models"
	"ai-usage-tracker/repositories"
	"ai-usage-tracker/validators"

	"github.com/rs/cors"
)

func healthHandler(repo *repositories.EventRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		if err := repo.CheckConnection(ctx); err != nil {
			log.Printf("Health check failed: %v", err)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)

			json.NewEncoder(w).Encode(map[string]string{
				"status":  "unhealthy",
				"message": "DynamoDB is unavailable",
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"status":  "online",
			"message": "API and DynamoDB are running",
		})
	}
}

func createEventHandler(repo *repositories.EventRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var event models.Event

		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		validationErrors := validators.ValidateEvent(event)

		if len(validationErrors) > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)

			json.NewEncoder(w).Encode(map[string][]string{
				"errors": validationErrors,
			})
			return
		}

		if err := repo.Save(r.Context(), event); err != nil {
			log.Printf("Error saving event: %v", err)
			http.Error(w, "Error saving event", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]string{
			"message":  "Event saved successfully",
			"event_id": event.EventID,
		})
	}
}

func developersHandler(repo *repositories.EventRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

		if len(parts) != 3 || parts[0] != "developers" || parts[1] == "" {
			http.Error(w, "Invalid URL", http.StatusBadRequest)
			return
		}

		developerID := parts[1]

		switch parts[2] {
		case "events":
			getDeveloperEvents(w, r, repo, developerID)

		case "summary":
			getDeveloperSummary(w, r, repo, developerID)

		default:
			http.NotFound(w, r)
		}
	}
}

func getDeveloperEvents(
	w http.ResponseWriter,
	r *http.Request,
	repo *repositories.EventRepository,
	developerID string,
) {
	limit := 20

	if limitParam := r.URL.Query().Get("limit"); limitParam != "" {
		parsedLimit, err := strconv.Atoi(limitParam)

		if err != nil || parsedLimit < 1 || parsedLimit > 100 {
			http.Error(w, "Limit must be between 1 and 100", http.StatusBadRequest)
			return
		}

		limit = parsedLimit
	}

	events, err := repo.ListByDeveloper(
		r.Context(),
		developerID,
		int32(limit),
	)

	if err != nil {
		log.Printf("Error listing events: %v", err)
		http.Error(w, "Error retrieving events", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string][]models.Event{
		"items": events,
	})
}

type ToolSummary struct {
	TotalEvents   int     `json:"total_events"`
	TotalQuantity float64 `json:"total_quantity"`
	TotalCostUSD  float64 `json:"total_cost_usd"`
}

type MonthlySummary struct {
	DeveloperID  string                 `json:"developer_id"`
	Month        string                 `json:"month"`
	TotalEvents  int                    `json:"total_events"`
	TotalCostUSD float64                `json:"total_cost_usd"`
	EventsByTool map[string]ToolSummary `json:"events_by_tool"`
	LastActivity *time.Time             `json:"last_activity"`
}

func calculateSummary(
	developerID string,
	month string,
	events []models.Event,
) MonthlySummary {
	summary := MonthlySummary{
		DeveloperID:  developerID,
		Month:        month,
		TotalEvents:  len(events),
		EventsByTool: make(map[string]ToolSummary),
	}

	for _, event := range events {
		summary.TotalCostUSD += event.CostUSD

		tool := summary.EventsByTool[event.Tool]
		tool.TotalEvents++
		tool.TotalQuantity += event.Quantity
		tool.TotalCostUSD += event.CostUSD
		summary.EventsByTool[event.Tool] = tool

		if summary.LastActivity == nil ||
			event.Timestamp.After(*summary.LastActivity) {
			lastActivity := event.Timestamp
			summary.LastActivity = &lastActivity
		}
	}

	return summary
}

func getDeveloperSummary(
	w http.ResponseWriter,
	r *http.Request,
	repo *repositories.EventRepository,
	developerID string,
) {
	month := r.URL.Query().Get("month")

	if month == "" {
		month = time.Now().UTC().Format("2006-01")
	}

	if _, err := time.Parse("2006-01", month); err != nil {
		http.Error(w, "Month must use YYYY-MM format", http.StatusBadRequest)
		return
	}

	events, err := repo.ListByDeveloperAndMonth(
		r.Context(),
		developerID,
		month,
	)

	if err != nil {
		log.Printf("Error retrieving monthly summary: %v", err)
		http.Error(w, "Error retrieving summary", http.StatusInternalServerError)
		return
	}

	summary := calculateSummary(developerID, month, events)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

func main() {
	dynamoClient := database.NewDynamoDBClient()
	eventRepository := repositories.NewEventRepository(dynamoClient)

	http.HandleFunc("/health", healthHandler(eventRepository))
	http.HandleFunc("/events", createEventHandler(eventRepository))
	http.HandleFunc("/developers/", developersHandler(eventRepository))

	corsHandler := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:4200"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	})

	log.Println("API running on http://localhost:8080")

	log.Fatal(http.ListenAndServe(
		":8080",
		corsHandler.Handler(http.DefaultServeMux),
	))
}
