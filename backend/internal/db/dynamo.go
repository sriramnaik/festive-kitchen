package db

import (
	"context"
	"festive-kitchen/backend/internal/models"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

type Client struct {
	ddb   *dynamodb.Client
	table string
}

func NewClient(ctx context.Context) (*Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}

	return &Client{ddb: dynamodb.NewFromConfig(cfg), table: os.Getenv("TABLE_NAME")}, nil
}

func (c *Client) GetRecipesAndSlots(ctx context.Context) ([]models.Recipe, []models.Slot, error) {
	out, err := c.ddb.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(c.table),
		KeyConditionExpression: aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: "KITCHEN#k1"},
		},
	})

	if err != nil {
		return nil, nil, err
	}

	recipes := []models.Recipe{}
	slots := []models.Slot{}

	for _, item := range out.Items {
		sk := item["SK"].(*types.AttributeValueMemberS).Value
		if strings.HasPrefix(sk, "RECIPE") {
			var r models.Recipe
			attributevalue.UnmarshalMap(item, &r)
			recipes = append(recipes, r)
		}
		if strings.HasPrefix(sk, "SLOT#") {
			var s models.Slot
			attributevalue.UnmarshalMap(item, &s)
			slots = append(slots, s)
		}
	}

	return recipes, slots, nil
}

func (c *Client) putItem(ctx context.Context, item any) error {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}
	_, err = c.ddb.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(c.table),
		Item:      av,
	})
	return err
}

func (c *Client) EnsureSeeded(ctx context.Context) error {
	recipes, _, err := c.GetRecipesAndSlots(ctx)
	if err != nil {
		return err
	}
	if len(recipes) > 0 {
		return nil
	}

	ist := time.FixedZone("IST", 5*3600+30*60)

	seedRecipes := []models.Recipe{
		{
			PK: "KITCHEN#k1", SK: "RECIPE#plum-cake", ID: "plum-cake",
			Name: "Rum Plum Cake (500g)", BakeMinutes: 90, UnitsPerBatch: 8,
			Ingredients: map[string]int{"flour_g": 250, "butter_g": 150, "dry_fruits_g": 150},
		},
		{
			PK: "KITCHEN#k1", SK: "RECIPE#sakinalu", ID: "sakinalu",
			Name: "Crispy Sakinalu (1kg)", BakeMinutes: 45, UnitsPerBatch: 12,
			Ingredients: map[string]int{"rice_flour_g": 700, "sesame_g": 100, "oil_ml": 200},
		},
		{
			PK: "KITCHEN#k1", SK: "RECIPE#ariselu", ID: "ariselu",
			Name: "Sweet Ariselu (1kg)", BakeMinutes: 50, UnitsPerBatch: 10,
			Ingredients: map[string]int{"rice_flour_g": 600, "jaggery_g": 350, "ghee_g": 100},
		},
	}

	seedSlots := []models.Slot{
		{
			PK: "KITCHEN#k1", SK: "SLOT#2026-12-24#1400", Label: "Dec 24 • 2:00 PM",
			DeadlineUnix: time.Date(2026, 12, 24, 14, 0, 0, 0, ist).Unix(),
			MaxUnits:     20, BookedUnits: 0, MaxOvenMinutes: 180, UsedOvenMinutes: 0, Version: 1,
		},
		{
			PK: "KITCHEN#k1", SK: "SLOT#2026-12-24#1700", Label: "Dec 24 • 5:00 PM",
			DeadlineUnix: time.Date(2026, 12, 24, 17, 0, 0, 0, ist).Unix(),
			MaxUnits:     20, BookedUnits: 0, MaxOvenMinutes: 240, UsedOvenMinutes: 0, Version: 1,
		},
		{
			PK: "KITCHEN#k1", SK: "SLOT#2026-12-24#2000", Label: "Dec 24 • 8:00 PM",
			DeadlineUnix: time.Date(2026, 12, 24, 20, 0, 0, 0, ist).Unix(),
			MaxUnits:     20, BookedUnits: 0, MaxOvenMinutes: 300, UsedOvenMinutes: 0, Version: 1,
		},
	}

	for _, r := range seedRecipes {
		if err := c.putItem(ctx, r); err != nil {
			return err
		}
	}
	for _, s := range seedSlots {
		if err := c.putItem(ctx, s); err != nil {
			return err
		}
	}
	return nil
}
