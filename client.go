package tbot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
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
	MultipartForm() (buf *bytes.Buffer, ctype string, err error)
}

func (c *Client) Do(method string, src, dst interface{}) (err error) {
	url := fmt.Sprintf("%s/bot%s/%s", c.conf.EndPoint, c.conf.AccessToken, method)

	ctype := "application/json"
	var body *bytes.Buffer

	fileSrc, ok := src.(fileRequest)
	isMultipart := ok && fileSrc.IsMultipart()
	if isMultipart {
		body, ctype, err = fileSrc.MultipartForm()
		if err != nil {
			return err
		}
	} else if src != nil {
		body = &bytes.Buffer{}
		if err := json.NewEncoder(body).Encode(src); err != nil {
			return err
		}
	}

	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", ctype)
	req.Header.Set("Content-Length", strconv.Itoa(body.Len()))

	res, err := c.conf.Client.Do(req)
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
