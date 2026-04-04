package mock

import (
	"context"
	"fmt"

	"test-backend-msgr04/internal/adapters/storage/memory"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/slot"
)

type Client struct{}

func New() *Client {
	return &Client{}
}

func (c *Client) CreateLink(_ context.Context, _ slot.Slot) (string, error) {
	return fmt.Sprintf("https://conference.local/%s", memory.NewUUID()), nil
}

var _ booking.ConferenceLinkProvider = (*Client)(nil)
