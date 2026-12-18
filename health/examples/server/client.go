package main

import (
	"context"
	"time"
)

// Client is a fake client implementing health.Checker interface.
type Client struct {
	name string
}

func NewClient(name string) *Client {
	return &Client{
		name: name,
	}
}

func (c *Client) String() string {
	return c.name
}

// CheckHealth mimics the health checking logic of the client.
func (c *Client) CheckHealth(context.Context) error {
	time.Sleep(100 * time.Millisecond)
	return nil
}
