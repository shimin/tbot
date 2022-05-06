package tbot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

type Client struct {
	conf *Config
}

func Connect(conf Config) (*Client, error) {
	if err := conf.Valid(); err != nil {
		return nil, err
	}
	b := &Client{conf: &conf}
	return b, nil
}

type fileRequest interface {
	IsMultipart() bool
	MultipartForm() (data []byte, ctype string, err error)
}

func (c *Client) Do(method string, src, dst interface{}) (err error) {
	url := fmt.Sprintf("%s/bot%s/%s", c.conf.EndPoint, c.conf.AccessToken, method)

	ctype := "application/json"
	var body []byte

	if req, ok := src.(fileRequest); ok && req.IsMultipart() {
		body, ctype, err = req.MultipartForm()
		if err != nil {
			return err
		}
	} else if src != nil {
		body, err = json.Marshal(src)
		if err != nil {
			return err
		}
	}

	res, err := c.conf.Client.Post(url, ctype, bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		println("status", res.StatusCode)
		return fmt.Errorf("status: %d", res.StatusCode)
	}

	data, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return err
	}
	var result clientResponse
	if err = json.Unmarshal(data, &result); err != nil {
		return err
	}
	if !result.OK {
		return &result
	}

	if dst == nil {
		return nil
	}
	switch v := dst.(type) {
	case *[]byte:
		*v = result.Result
	case *string:
		*v = string(result.Result)
	default:
		err = json.Unmarshal(result.Result, dst)
	}
	return err
}

// ==============================================================================

type clientResponse struct {
	OK bool `json:"ok"`

	ErrorCode   int    `json:"error_code"`
	Description string `json:"description"`

	Result jsonBytesField `json:"result"`
}

func (res *clientResponse) Error() string {
	if res.OK {
		return ""
	}
	return fmt.Sprintf("%d: %s", res.ErrorCode, res.Description)
}

type jsonBytesField []byte

func (r *jsonBytesField) UnmarshalJSON(b []byte) error {
	*r = b
	return nil
}

func (r jsonBytesField) MarshalJSON() ([]byte, error) {
	return r, nil
}
