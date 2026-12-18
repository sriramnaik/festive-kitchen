package db

import (
	"context"
	"crypto/rand"
	"errors"
	"festive-kitchen/backend/internal/models"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type Client struct {
	ddb   *dynamodb.Client
	table string
}

var (
	ErrInvalidOrder = errors.New("invalid order")
	ErrSlotConflict = errors.New("slot capacity exceeded")
)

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

func (c *Client) PlaceOrderAtomic(ctx context.Context, req models.PlaceOrderRequest) (*models.Order, error) {
	if len(req.Items) == 0 || strings.TrimSpace(req.CustomerName) == "" || req.SlotSK == "" {
		return nil, ErrInvalidOrder
	}

	recipes, slots, err := c.GetRecipesAndSlots(ctx)
	if err != nil {
		return nil, err
	}

	recipeMap := make(map[string]models.Recipe, len(recipes))

	for _, r := range recipes {
		recipeMap[r.ID] = r
	}

	var targetSlot *models.Slot
	for i := range slots {
		if slots[i].SK == req.SlotSK {
			targetSlot = &slots[i]
			break
		}
	}

	if targetSlot == nil {
		return nil, fmt.Errorf("%w : unknown slot %s", ErrInvalidOrder, req.SlotSK)
	}

	totalUnits := 0
	ovenMins := 0
	for _, item := range req.Items {
		if item.Qty <= 0 {
			return nil, fmt.Errorf("%w: quantity must be > 0", ErrInvalidOrder)
		}
		r, ok := recipeMap[item.RecipeID]
		if !ok {
			return nil, fmt.Errorf("%w: unknown recipe %s", ErrInvalidOrder, item.RecipeID)
		}
		totalUnits += item.Qty
		ovenMins += (item.Qty*r.BakeMinutes + r.UnitsPerBatch - 1) / r.UnitsPerBatch
	}

	maxAllowedBooked := targetSlot.MaxUnits - totalUnits
	maxAllowedOven := targetSlot.MaxOvenMinutes - ovenMins
	if maxAllowedBooked < 0 || maxAllowedOven < 0 {
		remaining := max(0, targetSlot.MaxUnits-targetSlot.BookedUnits)
		return nil, fmt.Errorf("%w: only %d units remaining", ErrSlotConflict, remaining)
	}

	var buf [4]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return nil, err
	}
	orderID := fmt.Sprintf("ord_%x", buf)

	order := models.Order{
		PK:            "KITCHEN#k1",
		SK:            "ORDER#" + orderID,
		OrderID:       orderID,
		CustomerName:  strings.TrimSpace(req.CustomerName),
		CustomerEmail: strings.TrimSpace(req.CustomerEmail),
		SlotSK:        req.SlotSK,
		Items:         req.Items,
		TotalUnits:    totalUnits,
		Status:        "CONFIRMED",
		CreatedAt:     time.Now().Unix(),
	}

	orderAV, err := attributevalue.MarshalMap(order)
	if err != nil {
		return nil, err
	}

	_, err = c.ddb.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{
				Update: &types.Update{
					TableName: aws.String(c.table),
					Key: map[string]types.AttributeValue{
						"PK": &types.AttributeValueMemberS{Value: "KITCHEN#k1"},
						"SK": &types.AttributeValueMemberS{Value: req.SlotSK},
					},
					UpdateExpression:    aws.String("SET booked_units = booked_units + :u, used_oven_minutes = used_oven_minutes + :m, version = version + :one"),
					ConditionExpression: aws.String("attribute_exists(SK) AND booked_units <= :maxBooked AND used_oven_minutes <= :maxOven"),
					ExpressionAttributeValues: map[string]types.AttributeValue{
						":u":         &types.AttributeValueMemberN{Value: strconv.Itoa(totalUnits)},
						":m":         &types.AttributeValueMemberN{Value: strconv.Itoa(ovenMins)},
						":one":       &types.AttributeValueMemberN{Value: "1"},
						":maxBooked": &types.AttributeValueMemberN{Value: strconv.Itoa(maxAllowedBooked)},
						":maxOven":   &types.AttributeValueMemberN{Value: strconv.Itoa(maxAllowedOven)},
					},
				},
			},
			{
				Put: &types.Put{
					TableName:           aws.String(c.table),
					Item:                orderAV,
					ConditionExpression: aws.String("attribute_not_exists(SK)"),
				},
			},
		},
	})
	if err != nil {
		var txErr *types.TransactionCanceledException
		if errors.As(err, &txErr) {
			return nil, ErrSlotConflict
		}
		return nil, err
	}

	return &order, nil
}
