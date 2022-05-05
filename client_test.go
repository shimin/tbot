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

	var offset int64 = 497141779
	for {
		updates, err := client.GetUpdates(&dto.RequestGetUpdates{
			Offset:  offset + 1,
			Limit:   100,
			Timeout: 10,
		})
		assert.NoError(t, err)

		for _, u := range updates {
			if u.UpdateID > offset {
				offset = u.UpdateID
			}
			println("offset", offset)

			if u.Message == nil {
				continue
			}

			switch u.Message.Text {
			case "board":
				_, err = client.SendMessage(&dto.RequestSendMessage{
					ChatID: u.Message.Chat.ID,
					Text:   "Держи keyboard",
					ReplyMarkup: dto.ReplyKeyboardMarkup{
						Keyboard: [][]dto.KeyboardButton{
							{
								dto.KeyboardButton{
									Text: "enter to google base",
									WebApp: &dto.WebAppInfo{
										URL: "https://google.com",
									},
								},
							},
						},
					},
				})
				assert.NoError(t, err)
			case "menu":
				_, err = client.SendMessage(&dto.RequestSendMessage{
					ChatID: u.Message.Chat.ID,
					Text:   "Держи кнопка-меню",
					ReplyMarkup: dto.InlineKeyboardMarkup{
						InlineKeyboard: [][]dto.InlineKeyboardButton{
							{
								dto.InlineKeyboardButton{
									Text: "enter to google app",
									WebApp: &dto.WebAppInfo{
										URL: "https://www.google.am/search?q=kek&source=lnms&tbm=isch",
									},
								},
							},
						},
					},
				})
				assert.NoError(t, err)
			case "off":
				err = client.SetChatMenuButton(&dto.RequestSetChatMenuButton{
					ChatID: u.Message.Chat.ID,
				})
				assert.NoError(t, err)
				_, err = client.SendMessage(&dto.RequestSendMessage{
					ChatID: u.Message.Chat.ID,
					Text:   "off",
					ReplyMarkup: dto.ReplyKeyboardRemove{
						RemoveKeyboard: true,
					},
				})
				assert.NoError(t, err)
			case "on":
				err = client.SetChatMenuButton(&dto.RequestSetChatMenuButton{
					ChatID: u.Message.Chat.ID,
					MenuButton: &dto.MenuButton{
						Type: dto.MenuButtonWebApp,
						Text: "Enter to yandex app",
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
