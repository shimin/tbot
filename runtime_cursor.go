package tbot

import "gitlab.com/tehidev/tbot/language"

type Cursor struct {
	ByUpdate bool `json:"byUpdate"`

	UserID int64 `json:"userID"`

	Language language.Code `json:"language"`

	ScriptName  string `json:"scriptName"`
	ScriptLine  int    `json:"scriptLine"`
	HandlerName string `json:"handlerName"`
}
