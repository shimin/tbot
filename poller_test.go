package tbot_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"gitlab.com/tehidev/tbot"
)

func TestPoller(t *testing.T) {
	accessToken := os.Getenv("ACCESS_TOKEN")
	if accessToken == "" {
		t.SkipNow()
	}

	ctx, cancel := context.WithCancel(context.TODO())
	defer cancel()

	client, err := tbot.Connect(tbot.Config{
		AccessToken: accessToken,
	})
	assert.NoError(t, err)

	handler := new(testPollerHandler)

	err = tbot.StartPoller(ctx, client, handler)
	assert.NoError(t, err)

	time.Sleep(time.Second * 20)
}

type testPollerHandler struct {
}

func (p *testPollerHandler) ServeUpdate(u *tbot.Update) {
	fmt.Println("ServeUpdate", u.Message.Text)
}

func (p *testPollerHandler) GetLastUpdate() (int64, error) {
	return 0, nil
}

func (p *testPollerHandler) PutLastUpdate(id int64) {
	fmt.Println("PutLastUpdate", id)
}

func (p *testPollerHandler) OnPollError(err error) {
	fmt.Println("OnPollError", err)
}
