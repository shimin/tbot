package tbot

import "gitlab.com/tehidev/go/tbot/language"

type Cursor struct {
	New bool `json:"-"`

	ChatID int64 `json:"chatID"`

	Language language.Code `json:"language"`

	StoryName  string `json:"storyName"`
	StoryLine  int    `json:"storyLine"`
	ActionName string `json:"actionName"`
}
