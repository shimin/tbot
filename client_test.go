package tbot_test

import (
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

	var offset int64 = 49714167
	for {
		updates, err := client.GetUpdates(&dto.RequestGetUpdates{
			Offset:  offset,
			Limit:   100,
			Timeout: 10,
		})
		assert.NoError(t, err)

		for _, u := range updates {
			offset = u.UpdateID + 1
			println("offset", offset)

			if u.Message == nil {
				continue
			}

			if u.Message.Text == "off" {
				err = client.SetChatMenuButton(&dto.RequestSetChatMenuButton{
					ChatID: u.Message.Chat.ID,
				})
				assert.NoError(t, err)
			} else if u.Message.Text == "on" {
				err = client.SetChatMenuButton(&dto.RequestSetChatMenuButton{
					ChatID: u.Message.Chat.ID,
					MenuButton: dto.MenuButtonWebApp{
						Type: "web_app",
						Text: "text app",
						WebApp: &dto.WebAppInfo{
							URL: "https://ya.ru",
						},
					},
				})
				assert.NoError(t, err)
			}

			_, err = client.SendMessage(&dto.RequestSendMessage{
				ChatID: u.Message.Chat.ID,
				Text:   u.Message.Text,
			})
			assert.NoError(t, err)
		}
	}
}
