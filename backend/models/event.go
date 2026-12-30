package models

import "time"

type Event struct {
	EventID     string    `json:"event_id" dynamodbav:"event_id"`
	DeveloperID string    `json:"developer_id" dynamodbav:"developer_id"`
	Tool        string    `json:"tool" dynamodbav:"tool"`
	Quantity    float64   `json:"quantity" dynamodbav:"quantity"`
	CostUSD     float64   `json:"cost_usd" dynamodbav:"cost_usd"`
	Timestamp   time.Time `json:"timestamp" dynamodbav:"timestamp"`
}
