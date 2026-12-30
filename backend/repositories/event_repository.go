
package repositories

import (
	"context"
	"errors"
	"fmt"

	"ai-usage-tracker/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type EventRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewEventRepository(client *dynamodb.Client) *EventRepository {
	return &EventRepository{
		client:    client,
		tableName: "AIUsageEvents",
	}
}

func (r *EventRepository) Save(ctx context.Context, event models.Event) error {
	item, err := attributevalue.MarshalMap(event)
	if err != nil {
		return fmt.Errorf("erro ao converter evento: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
		ConditionExpression: aws.String(
			"attribute_not_exists(developer_id)",
		),
	})

	if err != nil {
		var conditionalError *types.ConditionalCheckFailedException

		if errors.As(err, &conditionalError) {
			return fmt.Errorf("evento duplicado: %w", err)
		}

		return fmt.Errorf("erro ao salvar evento no DynamoDB: %w", err)
	}

	return nil
}

func (r *EventRepository) ListByDeveloper(
	ctx context.Context,
	developerID string,
	limit int32,
) ([]models.Event, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("developer_id = :developer_id"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":developer_id": &types.AttributeValueMemberS{
				Value: developerID,
			},
		},
		Limit:            aws.Int32(limit),
		ScanIndexForward: aws.Bool(false),
	})

	if err != nil {
		return nil, fmt.Errorf("erro ao consultar eventos: %w", err)
	}

	var events []models.Event

	err = attributevalue.UnmarshalListOfMaps(result.Items, &events)
	if err != nil {
		return nil, fmt.Errorf("erro ao converter eventos: %w", err)
	}

	return events, nil
}

func (r *EventRepository) ListByDeveloperAndMonth(
	ctx context.Context,
	developerID string,
	month string,
) ([]models.Event, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName: aws.String(r.tableName),
		KeyConditionExpression: aws.String(
			"developer_id = :developer_id AND begins_with(#ts, :month)",
		),
		ExpressionAttributeNames: map[string]string{
			"#ts": "timestamp",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":developer_id": &types.AttributeValueMemberS{
				Value: developerID,
			},
			":month": &types.AttributeValueMemberS{
				Value: month,
			},
		},
		ScanIndexForward: aws.Bool(false),
	})

	if err != nil {
		return nil, fmt.Errorf("erro ao consultar eventos do mês: %w", err)
	}

	var events []models.Event

	err = attributevalue.UnmarshalListOfMaps(result.Items, &events)
	if err != nil {
		return nil, fmt.Errorf("erro ao converter eventos: %w", err)
	}

	return events, nil
}

// CheckConnection verifica se a tabela DynamoDB está acessível.
func (r *EventRepository) CheckConnection(ctx context.Context) error {
	_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(r.tableName),
	})

	if err != nil {
		return fmt.Errorf("erro ao conectar ao DynamoDB: %w", err)
	}

	return nil
}
