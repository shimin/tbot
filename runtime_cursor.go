package tbot

import "gitlab.com/tehidev/tbot/language"

type Cursor struct {
	ChatID int64 `json:"chatID"`

	Language language.Code `json:"language"`

	ScriptName  string `json:"scriptName"`
	ScriptLine  int    `json:"scriptLine"`
	HandlerName string `json:"handlerName"`
}
