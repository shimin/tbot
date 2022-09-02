package tbot

import "gitlab.com/tehidev/lib/tbot/language"

type Cursor struct {
	New bool `json:"-"`

	ChatID int64 `json:"chatID"`

	Language language.Code `json:"language"`

	ScriptName  string `json:"scriptName"`
	ScriptLine  int    `json:"scriptLine"`
	HandlerName string `json:"handlerName"`
}
