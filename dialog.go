package tbot

import "strconv"

type Dialog struct {
	ChatID int64 `json:"chatID"`
	UserID int64 `json:"userID"`
}

func (d *Dialog) String() string {
	return strconv.FormatInt(d.ChatID, 10) + ":" + strconv.FormatInt(d.UserID, 10)
}
