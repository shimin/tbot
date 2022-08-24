package tbot_test

import (
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"gitlab.com/tehidev/tbot"
	"gitlab.com/tehidev/tbot/language"
)

var testCalculatorScript = `
scripts:
  default:
    - listen
  start:
    - send_message:
        text: $welcome_text
    - printing_status:
        delay: 2s
    - select_language
  select_language:
    - select_user_language:
        text: $select_language_text
        ru_text: 🇷🇺 RU
        en_text: 🇺🇸 EN
    - print_instruction
  print_instruction:
    - send_message:
        text: $instruction_text
    - printing_status:
        delay: 2s
    - listen
  listen:
    - set_commands_and_listen:
        on_start: start
        on_language: select_language
        on_instruction: print_instruction
        on_input_numbers: input_numbers
        msg_text: $listen_msg_text
        cmd_btn_text: $commands_btn_text
        cmd_start: /start
        cmd_start_desc: $commands_desc_start
        cmd_instruction: /instruction
        cmd_instruction_desc: $commands_desc_instruction
        cmd_language: /language
        cmd_language_desc: $commands_desc_language
  input_numbers:
    - enter_number:
        store_to: number_first
        text: $input_number_text_1
        err_text: $input_number_err_text
    - enter_number:
        store_to: number_second
        text: $input_number_text_2
        err_text: $input_number_err_text
    - print_result:
        result_text: $result_text
        where_1: number_first
        where_2: number_second
    - printing_status:
        delay: 2s
    - listen

strings:
  welcome_text:
    en: |
      Hello!
      I'm a Calculator bot. 🤖
    ru: |
      Здравствуйте!
      Я бот Калькулятор. 🤖
  select_language_text:
    en: Select language
    ru: Выберите язык
  instruction_text:
    en: You type two numbers. We are will calculate result
    ru: Вы просто вводите два числа, а мы вычисляем результат
  commands_btn_text:
    en: Menu
    ru: Меню
  commands_desc_start:
    en: Restart
    ru: Начать с начала
  commands_desc_instruction:
    en: Instruction
    ru: Инструкция
  commands_desc_language:
    en: Change language
  input_number_err_text:
    en: Wrong number
    ru: Неверное число
  input_number_text_1:
    en: Enter first number
    ru: Введите первое число
  input_number_text_2:
    en: Enter second number
    ru: Введите второе число
  result_text:
    en: 'Result'
    ru: 'Результат'
  listen_msg_text:
    en: Select action
    ru: Выберите действие
`

func TestRuntime(t *testing.T) {
	accessToken := os.Getenv("RUNTIME_ACCESS_TOKEN")
	if accessToken == "" {
		t.SkipNow()
	}

	client, err := tbot.NewClient().
		WithAccessToken(accessToken).
		Build()
	assert.NoError(t, err)

	runtime, err := tbot.NewRuntime().
		WithDefaultLanguage(language.English).
		WithDescriptionData([]byte(testCalculatorScript)).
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

			var lastMsgID int64
			if ctx.GetJSON(lastMsgKey, &lastMsgID) == nil {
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

		if err := client.DeleteUserCommands(ctx.Cursor.UserID); err != nil {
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
		if err = ctx.SetJSON(lastMsgKey, msg.ID); err != nil {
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

		if err := client.DeleteUserCommands(ctx.Cursor.UserID); err != nil {
			return err
		}

		_, err := client.SendMessage(&tbot.RequestSendMessage{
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

					var lastMsgID int64
					if ctx.GetJSON(lastListenMsgKey, &lastMsgID) == nil {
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
		if err = ctx.SetJSON(lastListenMsgKey, msg.ID); err != nil {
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
