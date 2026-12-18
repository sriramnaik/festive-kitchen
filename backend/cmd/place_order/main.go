package main

import (
	"context"
	"encoding/json"
	"errors"
	"festive-kitchen/backend/internal/db"
	"festive-kitchen/backend/internal/models"
	"festive-kitchen/backend/internal/respond"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body models.PlaceOrderRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respond.Error(http.StatusBadRequest, "invalid JSON body"), nil
	}

	client, err := db.NewClient(ctx)
	if err != nil {
		return respond.Error(http.StatusInternalServerError, err.Error()), nil
	}

	order, err := client.PlaceOrderAtomic(ctx, body)
	if err != nil {
		switch {
		case errors.Is(err, db.ErrInvalidOrder):
			return respond.Error(http.StatusBadRequest, err.Error()), nil
		case errors.Is(err, db.ErrSlotConflict):
			return respond.Error(http.StatusConflict, err.Error()), nil
		default:
			return respond.Error(http.StatusInternalServerError, err.Error()), nil
		}
	}

	return respond.JSON(http.StatusCreated, map[string]any{
		"order_id":    order.OrderID,
		"status":      order.Status,
		"total_units": order.TotalUnits,
	}), nil
}

func main() {
	lambda.Start(handler)
}
