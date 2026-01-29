package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"

	"DonatePage/pkg/stripeutils"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/joho/godotenv"
	"github.com/stripe/stripe-go/v84"
	session "github.com/stripe/stripe-go/v84/checkout/session"
)

type payload struct {
	Amount   *int   `json:"amount"`
	Currency string `json:"currency"`
}

func init() {
	_ = godotenv.Load()
}

func Handler(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	donationAmount := 30
	currency := stripeutils.DefaultCurrency

	if event.HTTPMethod == http.MethodPost {
		bodyBytes := []byte(event.Body)
		if event.IsBase64Encoded {
			decoded, err := base64.StdEncoding.DecodeString(event.Body)
			if err != nil {
				return jsonError(http.StatusBadRequest, "Invalid base64 payload")
			}
			bodyBytes = decoded
		}
		var p payload
		if err := json.Unmarshal(bodyBytes, &p); err != nil {
			return jsonError(http.StatusBadRequest, "Invalid JSON payload")
		}
		if p.Amount == nil {
			return jsonError(http.StatusBadRequest, "Missing amount in request")
		}
		donationAmount = *p.Amount
		if p.Currency != "" {
			currency = stripeutils.NormalizeCurrency(p.Currency)
		}
	}

	currency = stripeutils.NormalizeCurrency(currency)
	if currency == "" {
		currency = stripeutils.DefaultCurrency
	}
	if err := stripeutils.EnsureCurrencySupported(currency); err != nil {
		return jsonError(http.StatusBadRequest, err.Error())
	}
	if donationAmount <= 0 {
		return jsonError(http.StatusBadRequest, "Invalid amount (must be an integer greater than 0)")
	}
	if err := stripeutils.EnforceCurrencyMinimum(currency, donationAmount); err != nil {
		return jsonError(http.StatusBadRequest, err.Error())
	}

	unitAmount := donationAmount * 100
	if unitAmount < 100 {
		return jsonError(http.StatusBadRequest, "Donation amount too small. Increase donation amount.")
	}

	_, secretKey := stripeutils.GetStripeKeys()
	if err := stripeutils.ValidateSecretKey(secretKey); err != nil {
		return jsonError(http.StatusInternalServerError, err.Error())
	}

	stripe.Key = secretKey
	baseURL := stripeutils.BuildBaseURLFromHeaders(event.Headers["X-Forwarded-Proto"], headerValue(event.Headers, "X-Forwarded-Host", "Host"))

	params := &stripe.CheckoutSessionParams{
		SuccessURL: stripe.String(baseURL + "success?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:  stripe.String(baseURL + "cancelled/"),
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
	}

	params.PaymentMethodTypes = stripe.StringSlice([]string{"card"})
	params.LineItems = []*stripe.CheckoutSessionLineItemParams{
		{
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency:   stripe.String(currency),
				UnitAmount: stripe.Int64(int64(unitAmount)),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripe.String("Donate"),
				},
			},
			Quantity: stripe.Int64(1),
		},
	}

	sess, err := session.New(params)
	if err != nil {
		return jsonError(http.StatusInternalServerError, err.Error())
	}

	body, _ := json.Marshal(map[string]string{"sessionId": sess.ID})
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

func headerValue(headers map[string]string, names ...string) string {
	for _, name := range names {
		if v, ok := headers[name]; ok && v != "" {
			return v
		}
		lower := strings.ToLower(name)
		for key, val := range headers {
			if strings.ToLower(key) == lower && val != "" {
				return val
			}
		}
	}
	return ""
}
