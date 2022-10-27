package tbot

import "gitlab.com/tehidev/go/tbot/language"

type Cursor struct {
	ChatID int64 `json:"chatID"`

	Language language.Code `json:"language"`

	BranchName string `json:"branchName"`
	BranchLine int    `json:"branchLine"`
	ActionName string `json:"actionName"`
}
