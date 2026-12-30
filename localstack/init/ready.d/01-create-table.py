import boto3
import os

print("Verificando tabela AIUsageEvents...")

dynamodb = boto3.client(
    "dynamodb",
    endpoint_url="http://localhost:4566",
    region_name="us-east-1",
    aws_access_key_id="test",
    aws_secret_access_key="test"
)

try:
    dynamodb.describe_table(
        TableName="AIUsageEvents"
    )

    print("Tabela AIUsageEvents já existe.")

except dynamodb.exceptions.ResourceNotFoundException:
    print("Criando tabela AIUsageEvents...")

    dynamodb.create_table(
        TableName="AIUsageEvents",
        AttributeDefinitions=[
            {
                "AttributeName": "developer_id",
                "AttributeType": "S"
            },
            {
                "AttributeName": "timestamp",
                "AttributeType": "S"
            }
        ],
        KeySchema=[
            {
                "AttributeName": "developer_id",
                "KeyType": "HASH"
            },
            {
                "AttributeName": "timestamp",
                "KeyType": "RANGE"
            }
        ],
        BillingMode="PAY_PER_REQUEST"
    )

    print("Tabela AIUsageEvents criada com sucesso!")