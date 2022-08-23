package tbot

import "gitlab.com/tehidev/tbot/language"

type Cursor struct {
	OnUpdate bool `json:"onUpdate"`

	UserID int64 `json:"userID"`

	Language language.Code `json:"language"`

	ScriptName  string `json:"scriptName"`
	ScriptLine  int    `json:"scriptLine"`
	HandlerName string `json:"handlerName"`
}
