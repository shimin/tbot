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

func (p *testPollerHandler) Serve(u *tbot.Update) {
	fmt.Println("Serve", u.Message.Text)
}

func (p *testPollerHandler) GetLastUpdate() (int64, error) {
	return 0, nil
}

func (p *testPollerHandler) SetLastUpdate(id int64) {
	fmt.Println("SetLastUpdate", id)
}

func (p *testPollerHandler) OnError(err error) {
	fmt.Println("OnError", err)
}
