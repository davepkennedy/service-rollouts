package internal

import (
	"context"
	"encoding/json"

	"github.com/carlmjohnson/requests"
	cleanhttp "github.com/hashicorp/go-cleanhttp"
	// retryablehttp "github.com/hashicorp/go-retryablehttp"
)

type Calculator struct {
	offset int
	url    string
}

type request struct {
	A int `json:"a"`
	B int `json:"b"`
}

type response struct {
	Result int `json:"result"`
}

func NewCalculator(offset int, url string) *Calculator {
	return &Calculator{
		offset: offset,
		url:    url,
	}
}

func (c *Calculator) handleRequest(ctx context.Context, a, b int, op string) (int, error) {
	body, err := json.Marshal(request{A: a, B: b})
	if err != nil {
		return 0, err
	}
	var response response
	err = requests.New().
		Client(cleanhttp.DefaultPooledClient()).
		BaseURL(c.url).Path(op).
		ContentType("application/json").
		BodyBytes(body).
		ToJSON(&response).
		Fetch(ctx)
	if err != nil {
		return 0, err
	}
	return response.Result + c.offset, nil
}

func (c *Calculator) Add(ctx context.Context, a, b int) (int, error) {
	return c.handleRequest(ctx, a, b, "add")
}

func (c *Calculator) Subtract(ctx context.Context, a, b int) (int, error) {
	return c.handleRequest(ctx, a, b, "subtract")
}

func (c *Calculator) Multiply(ctx context.Context, a, b int) (int, error) {
	return c.handleRequest(ctx, a, b, "multiply")
}

func (c *Calculator) Divide(ctx context.Context, a, b int) (int, error) {
	return c.handleRequest(ctx, a, b, "divide")
}
