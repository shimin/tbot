package tbot_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/knopkalab/tbot"
)

func TestTBot(t *testing.T) {
	client, err := tbot.Connect(tbot.Config{
		AccessToken: "",
	})
	assert.NoError(t, err)

	var offset int64 = 497141804
	for {
		updates, err := client.GetUpdates(&tbot.RequestGetUpdates{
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
				_, err = client.SendMessage(&tbot.RequestSendMessage{
					ChatID: u.Message.Chat.ID,
					Text:   "Держи keyboard",
					ReplyMarkup: tbot.ReplyKeyboardMarkup{
						Keyboard: [][]tbot.KeyboardButton{
							{
								tbot.KeyboardButton{
									Text: "enter to google base",
									WebApp: &tbot.WebAppInfo{
										URL: "https://google.com",
									},
								},
							},
						},
					},
				})
				assert.NoError(t, err)
			case "menu":
				_, err = client.SendMessage(&tbot.RequestSendMessage{
					ChatID: u.Message.Chat.ID,
					Text:   "Держи кнопка-меню",
					ReplyMarkup: tbot.InlineKeyboardMarkup{
						InlineKeyboard: [][]tbot.InlineKeyboardButton{
							{
								tbot.InlineKeyboardButton{
									Text: "enter to google app",
									WebApp: &tbot.WebAppInfo{
										URL: "https://www.google.am/search?q=kek&source=lnms&tbm=isch",
									},
								},
							},
						},
					},
				})
				assert.NoError(t, err)
			case "off":
				err = client.SetChatMenuButton(&tbot.RequestSetChatMenuButton{
					ChatID: u.Message.Chat.ID,
				})
				assert.NoError(t, err)
				_, err = client.SendMessage(&tbot.RequestSendMessage{
					ChatID: u.Message.Chat.ID,
					Text:   "off",
					ReplyMarkup: tbot.ReplyKeyboardRemove{
						RemoveKeyboard: true,
					},
				})
				assert.NoError(t, err)
			case "on":
				err = client.SetChatMenuButton(&tbot.RequestSetChatMenuButton{
					ChatID: u.Message.Chat.ID,
					MenuButton: &tbot.MenuButton{
						Type: tbot.MenuButtonWebApp,
						Text: "Enter to yandex app",
						WebApp: &tbot.WebAppInfo{
							URL: "https://ya.ru",
						},
					},
				})
				assert.NoError(t, err)
			case "photo":
				_, err = client.SendPhoto(&tbot.RequestSendPhoto{
					ChatID:  u.Message.Chat.ID,
					Caption: "take photo!",
					Photo:   tbot.NewFileURL("https://photolemur.com/uploads/blog/unnamed.jpg"),
				})
				assert.NoError(t, err)
			}

			_, err = client.SendMessage(&tbot.RequestSendMessage{
				ChatID: u.Message.Chat.ID,
				Text:   u.Message.Text,
			})
			assert.NoError(t, err)
		}
	}
}
