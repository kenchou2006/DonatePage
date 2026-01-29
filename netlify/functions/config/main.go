package main

import (
	"context"
	"encoding/json"
	"net/http"

	"DonatePage/pkg/stripeutils"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Load()
}

func Handler(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	pk, err := stripeutils.GetPublishableKey()
	if err != nil {
		return jsonError(http.StatusInternalServerError, err.Error())
	}
	body, _ := json.Marshal(map[string]string{"publicKey": pk})
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Headers:    jsonHeaders(),
		Body:       string(body),
	}, nil
}

func main() {
	lambda.Start(Handler)
}

func jsonError(status int, message string) (events.APIGatewayProxyResponse, error) {
	payload, _ := json.Marshal(map[string]string{"error": message})
	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers:    jsonHeaders(),
		Body:       string(payload),
	}, nil
}

func jsonHeaders() map[string]string {
	return map[string]string{"Content-Type": "application/json"}
}
