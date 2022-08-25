package tbot

type BotHandler interface {
	ServeUpdate(*Update) error
	OnTBotError(error)
}
