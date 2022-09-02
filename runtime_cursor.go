package tbot

import "gitlab.com/tehidev/lib/tbot/language"

type Cursor struct {
	New bool `json:"-"`

	ChatID int64 `json:"chatID"`

	Language language.Code `json:"language"`

	StoryName   string `json:"storyName"`
	StoryLine   int    `json:"storyLine"`
	HandlerName string `json:"handlerName"`
}
