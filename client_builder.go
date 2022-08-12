package tbot

import (
	"errors"
	"net/http"
)

func NewClient() *ClientBuilder {
	return &ClientBuilder{client: &Client{
		http:     http.DefaultClient,
		endPoint: "https://api.telegram.org",
	}}
}

type ClientBuilder struct {
	client *Client
}

func (b *ClientBuilder) WithHTTPClient(client *http.Client) *ClientBuilder {
	b.client.http = client
	return b
}

func (b *ClientBuilder) WithEndPoint(endPoint string) *ClientBuilder {
	b.client.endPoint = endPoint
	return b
}

func (b *ClientBuilder) WithAccessToken(accessToken string) *ClientBuilder {
	b.client.accessToken = accessToken
	return b
}

func (b *ClientBuilder) Build() (*Client, error) {
	switch {
	case b.client.http == nil:
		return nil, errors.New("http.Client is no set")
	case b.client.endPoint == "":
		return nil, errors.New("tg.EndPoint is no set")
	case b.client.accessToken == "":
		return nil, errors.New("tg.AccessToken is no set")
	}
	return b.client, nil
}
