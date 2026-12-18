package respond

import (
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

var corsHeaders = map[string]string{
	"Content-Type":                 "application/json",
	"Access-Control-Allow-Origin":  "*",
	"Access-Control-Allow-Headers": "Content-Type,Authorization,X-Baker-Key",
	"Access-Control-Allow-Methods": "GET,POST,DELETE,OPTIONS",
}

// JSON serializes payload into an API Gateway proxy response with CORS headers.
func JSON(status int, payload any) events.APIGatewayProxyResponse {
	body, err := json.Marshal(payload)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Headers:    corsHeaders,
			Body:       `{"error":"failed to marshal response"}`,
		}
	}
	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers:    corsHeaders,
		Body:       string(body),
	}
}

// Error returns a structured JSON error payload with CORS headers.
func Error(status int, msg string) events.APIGatewayProxyResponse {
	return JSON(status, map[string]string{"error": msg})
}
