package main

import (
	"context"
	"festive-kitchen/backend/internal/db"
	"festive-kitchen/backend/internal/models"
	"festive-kitchen/backend/internal/respond"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func handler(ctx context.Context, _ events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	client, err := db.NewClient(ctx)
	if err != nil {
		return respond.Error(http.StatusInternalServerError, err.Error()), nil
	}

	if err := client.EnsureSeeded(ctx); err != nil {
		return respond.Error(http.StatusInternalServerError, err.Error()), nil
	}

	recipes, slots, err := client.GetRecipesAndSlots(ctx)
	if err != nil {
		return respond.Error(http.StatusInternalServerError, err.Error()), nil
	}

	return respond.JSON(http.StatusOK, models.SlotsResponse{
		Recipes: recipes,
		Slots:   slots,
	}), nil
}

func main() {
	lambda.Start(handler)
}
