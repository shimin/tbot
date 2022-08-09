package tbot_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"gitlab.com/tehidev/tbot"
)

func TestPoller(t *testing.T) {
	accessToken := os.Getenv("POLLER_ACCESS_TOKEN")
	if accessToken == "" {
		t.SkipNow()
	}

	client, err := tbot.Connect(tbot.Config{
		AccessToken: accessToken,
	})
	assert.NoError(t, err)

	handler := new(testPollerHandler)

	poller, err := tbot.StartPoller(client, handler)
	assert.NoError(t, err)
	defer poller.Stop()

	time.Sleep(time.Second * 20)
}

type testPollerHandler struct {
}

func (p *testPollerHandler) ServeUpdate(u *tbot.Update) error {
	fmt.Println("ServeUpdate", u.Message.Text)
	return nil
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
