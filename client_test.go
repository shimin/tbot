package tbot_test

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/knopkalab/tbot"
	"gitlab.com/knopkalab/tbot/dto"
)

func TestTBot(t *testing.T) {
	client, err := tbot.Connect(tbot.Config{
		AccessToken: "",
	})
	assert.NoError(t, err)

	updates, err := client.GetUpdates(&dto.RequestGetUpdates{
		Offset:  497141648 + 1,
		Limit:   100,
		Timeout: 10,
	})
	assert.NoError(t, err)

	data, err := json.Marshal(updates)
	assert.NoError(t, err)

	ioutil.WriteFile("updates.json", data, os.ModePerm)
}
