package tbot_test

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"gitlab.com/tehidev/tbot"
	"gitlab.com/tehidev/tbot/language"
)

func TestRuntime(t *testing.T) {
	accessToken := os.Getenv("RUNTIME_ACCESS_TOKEN")
	if accessToken == "" {
		t.SkipNow()
	}

	client, err := tbot.NewClient().
		WithAccessToken(accessToken).
		Build()
	assert.NoError(t, err)

	errorHandler := func(err error) {
		log.Println("bot error", err)
	}

	runtime, err := tbot.NewRuntime().
		// WithStorage()
		// WithDescriptionData([]byte("yaml file data"))
		WithDescriptionFile("runtime_test_script.yml").
		WithDefaultLanguage(language.English).
		WithErrorHandler(errorHandler).
		WithHandler("printing_status", handlerPrintingStatus(client)).
		WithHandler("send_message", handlerSendMessage(client)).
		WithHandler("select_user_language", handlerSelectUserLanguage(client)).
		WithHandler("set_commands_and_listen", handlerSetCommandsAndListen(client)).
		WithHandler("enter_number", handlerEnterNumber(client)).
		WithHandler("print_result", handlerPrintResult(client)).
		Build()
	assert.NoError(t, err)
	defer runtime.Wait()

	queue, err := tbot.NewQueue().
		WithHandler(runtime).
		Start()
	assert.NoError(t, err)
	defer queue.Stop()

	poller, err := tbot.NewPoller().
		WithClient(client).
		WithHandler(queue).
		Start()
	assert.NoError(t, err)
	defer poller.Stop()

	time.Sleep(time.Minute * 10)
}

func handlerPrintingStatus(client *tbot.Client) tbot.Handler {
	return func(ctx *tbot.Context) error {
		err := client.SendChatAction(&tbot.RequestSendChatAction{
			ChatID: ctx.Cursor.UserID,
			Action: tbot.ChatActionTyping,
		})
		if err != nil {
			return err
		}
		dur, err := ctx.ParamDuration("delay")
		if err != nil {
			return err
		}
		time.Sleep(dur)

		return ctx.Next()
	}
}

func handlerSendMessage(client *tbot.Client) tbot.Handler {
	return func(ctx *tbot.Context) error {
		_, err := client.SendMessage(&tbot.RequestSendMessage{
			ChatID: ctx.Cursor.UserID,
			Text:   ctx.Param("text"),
		})
		if err != nil {
			return err
		}
		return ctx.Next()
	}
}

func handlerSelectUserLanguage(client *tbot.Client) tbot.Handler {
	const lastMsgKey = "last_language_msg_id"

	return func(ctx *tbot.Context) error {
		getMarkup := func(markUpdated string) *tbot.InlineKeyboardMarkup {
			markup := &tbot.InlineKeyboardMarkup{InlineKeyboard: [][]*tbot.InlineKeyboardButton{{
				{Text: ctx.Param("en_text"), CallbackData: "en"},
				{Text: ctx.Param("ru_text"), CallbackData: "ru"},
			}}}
			for _, line := range markup.InlineKeyboard {
				for _, col := range line {
					if col.CallbackData == markUpdated {
						col.Text = "✅ " + col.Text
						break
					}
				}
			}
			return markup
		}

		if ctx.Update != nil && ctx.Update.CallbackQuery != nil {
			client.SendCallbackQueryAnswer(&tbot.RequestCallbackQueryAnswer{
				CallbackQueryID: ctx.Update.CallbackQuery.ID,
			})

			if lastMsgID, err := ctx.GetInt64(lastMsgKey); err == nil {
				client.EditMessageReplyMarkup(&tbot.RequestEditMessageReplyMarkup{
					ChatID:      ctx.Cursor.UserID,
					MessageID:   lastMsgID,
					ReplyMarkup: getMarkup(ctx.Update.CallbackQuery.Data),
				})
			}

			switch ctx.Update.CallbackQuery.Data {
			case "ru":
				ctx.Cursor.Language = language.Russian
				return ctx.Next()
			case "en":
				ctx.Cursor.Language = language.English
				return ctx.Next()
			default:
			}
		}

		err := client.DeleteUserCommands(&tbot.RequestDeleteMyCommands{Scope: &tbot.BotCommandScope{
			UserID: ctx.Cursor.UserID,
			Type:   tbot.BotCommandScopeTypeChat,
		}})
		if err != nil {
			return err
		}

		msg, err := client.SendMessage(&tbot.RequestSendMessage{
			ChatID:      ctx.Cursor.UserID,
			Text:        ctx.Param("text"),
			ReplyMarkup: getMarkup(""),
		})
		if err != nil {
			return err
		}
		if err = ctx.SetInt64(lastMsgKey, msg.ID); err != nil {
			return err
		}

		return nil
	}
}

func handlerEnterNumber(client *tbot.Client) tbot.Handler {
	return func(ctx *tbot.Context) error {
		if ctx.Update != nil && ctx.Update.Message != nil {
			number, err := strconv.Atoi(ctx.Update.Message.Text)
			if err != nil {
				_, err = client.SendMessage(&tbot.RequestSendMessage{
					ChatID: ctx.Cursor.UserID,
					Text:   ctx.Param("err_text"),
				})
				return err
			}

			if err = ctx.SetJSON(ctx.Param("store_to"), number); err != nil {
				return err
			}
			return ctx.Next()
		}

		err := client.DeleteUserCommands(&tbot.RequestDeleteMyCommands{Scope: &tbot.BotCommandScope{
			UserID: ctx.Cursor.UserID,
			Type:   tbot.BotCommandScopeTypeChat,
		}})
		if err != nil {
			return err
		}

		_, err = client.SendMessage(&tbot.RequestSendMessage{
			ChatID: ctx.Cursor.UserID,
			Text:   ctx.Param("text"),
		})
		return err
	}
}

func handlerPrintResult(client *tbot.Client) tbot.Handler {
	return func(ctx *tbot.Context) error {
		var number1, number2 int

		if err := ctx.GetJSON(ctx.Param("where_1"), &number1); err != nil {
			return err
		}
		if err := ctx.GetJSON(ctx.Param("where_2"), &number2); err != nil {
			return err
		}

		var result int

		action, err := ctx.GetString("action")
		if err != nil {
			return err
		}
		switch action {
		case "+":
			result = number1 + number2
		case "-":
			result = number1 - number2
		case "*":
			result = number1 * number2
		case "/":
			result = number1 / number2
		}

		_, err = client.SendMessage(&tbot.RequestSendMessage{
			ChatID: ctx.Cursor.UserID,
			Text:   fmt.Sprintf("%s: %d", ctx.Param("result_text"), result),
		})
		if err != nil {
			return err
		}

		return ctx.Next()
	}
}

func handlerSetCommandsAndListen(client *tbot.Client) tbot.Handler {
	getMarkup := func(markUpdated string) *tbot.InlineKeyboardMarkup {
		markup := &tbot.InlineKeyboardMarkup{InlineKeyboard: [][]*tbot.InlineKeyboardButton{
			{
				{Text: "+", CallbackData: "+"},
				{Text: "-", CallbackData: "-"},
			},
			{
				{Text: "*", CallbackData: "*"},
				{Text: "/", CallbackData: "/"},
			},
		}}
		for _, line := range markup.InlineKeyboard {
			for _, col := range line {
				if col.CallbackData == markUpdated {
					col.Text = "✅ " + col.Text
					break
				}
			}
		}
		return markup
	}

	const lastListenMsgKey = "last_listen_msg_id"

	return func(ctx *tbot.Context) error {
		if ctx.Update != nil {
			if query := ctx.Update.CallbackQuery; query != nil {
				client.SendCallbackQueryAnswer(&tbot.RequestCallbackQueryAnswer{
					CallbackQueryID: query.ID,
				})

				switch query.Data {
				case "+", "-", "*", "/":
					if err := ctx.SetString("action", query.Data); err != nil {
						return err
					}

					if lastMsgID, err := ctx.GetInt64(lastListenMsgKey); err == nil {
						client.EditMessageReplyMarkup(&tbot.RequestEditMessageReplyMarkup{
							ChatID:      ctx.Cursor.UserID,
							MessageID:   lastMsgID,
							ReplyMarkup: getMarkup(query.Data),
						})
					}

					return ctx.JumpParam("on_input_numbers")
				}
			} else if msg := ctx.Update.Message; msg != nil {
				switch msg.Text {
				case ctx.Param("cmd_start"):
					return ctx.JumpParam("on_start")
				case ctx.Param("cmd_instruction"):
					return ctx.JumpParam("on_instruction")
				case ctx.Param("cmd_language"):
					return ctx.JumpParam("on_language")
				default:
					client.SendMessage(&tbot.RequestSendMessage{
						ChatID: ctx.Cursor.UserID,
						Text:   fmt.Sprintf("'%s' ?", msg.Text),
					})
				}
			}
			return nil
		}

		msg, err := client.SendMessage(&tbot.RequestSendMessage{
			ChatID:      ctx.Cursor.UserID,
			Text:        ctx.Param("msg_text"),
			ReplyMarkup: getMarkup(""),
		})
		if err != nil {
			return err
		}
		if err = ctx.SetInt64(lastListenMsgKey, msg.ID); err != nil {
			return err
		}

		err = client.SetMyCommands(&tbot.RequestSetMyCommands{
			Scope: &tbot.BotCommandScope{
				Type:   tbot.BotCommandScopeTypeChat,
				ChatID: ctx.Cursor.UserID,
			},
			Commands: []*tbot.BotCommand{
				{Command: ctx.Param("cmd_start"), Description: ctx.Param("cmd_start_desc")},
				{Command: ctx.Param("cmd_instruction"), Description: ctx.Param("cmd_instruction_desc")},
				{Command: ctx.Param("cmd_language"), Description: ctx.Param("cmd_language_desc")},
			},
		})
		if err != nil {
			return err
		}

		err = client.SetChatMenuButton(&tbot.RequestSetChatMenuButton{
			ChatID: ctx.Cursor.UserID,
			MenuButton: &tbot.MenuButton{
				Type: tbot.MenuButtonCommands,
				Text: ctx.Param("cmd_btn_text"),
			},
		})
		return err
	}
}
