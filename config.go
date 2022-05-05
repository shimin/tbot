package tbot

import (
	"errors"
	"net/http"
)

type Config struct {
	Client      *http.Client
	EndPoint    string
	AccessToken string
}

func (c *Config) Valid() error {
	if c.Client == nil {
		c.Client = http.DefaultClient
	}
	if c.EndPoint == "" {
		c.EndPoint = "https://api.telegram.org"
	}
	if c.AccessToken == "" {
		return errors.New("access token no set")
	}
	return nil
}
