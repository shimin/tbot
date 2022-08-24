package tbot

import "fmt"

func (c *Client) GetMe() (*User, error) {
	var res User
	return &res, c.Do("getMe", nil, &res)
}

func (c *Client) SendInvoice(chatID int64, req *RequestSendInvoice) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("sendInvoice", req, &res)
}

func (c *Client) SendMessage(chatID int64, req *RequestSendMessage) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("sendMessage", req, &res)
}

func (c *Client) SendMessageText(chatID int64, text string) (*Message, error) {
	return c.SendMessage(chatID, &RequestSendMessage{
		Text: text,
	})
}

func (c *Client) ForwardMessage(chatID int64, req *RequestForwardMessage) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("forwardMessage", req, &res)
}

func (c *Client) SendPhoto(chatID int64, req *RequestSendPhoto) (*Message, error) {
	req.ChatID = chatID
	// may be with files
	var res Message
	return &res, c.Do("sendPhoto", req, &res)
}

func (c *Client) SendAudio(chatID int64, req *RequestSendAudio) (*Message, error) {
	req.ChatID = chatID
	// may be with files
	var res Message
	return &res, c.Do("sendAudio", req, &res)
}

func (c *Client) SendDocument(chatID int64, req *RequestSendDocument) (*Message, error) {
	req.ChatID = chatID
	// may be with files
	var res Message
	return &res, c.Do("sendDocument", req, &res)
}

func (c *Client) SendVideo(chatID int64, req *RequestSendVideo) (*Message, error) {
	req.ChatID = chatID
	// may be with files
	var res Message
	return &res, c.Do("sendVideo", req, &res)
}

func (c *Client) SendMediaGroup(chatID int64, req *RequestSendMediaGroup) ([]*Message, error) {
	req.ChatID = chatID
	for _, item := range req.Media {
		item.SetInputMediaType()
	}
	var res []*Message
	return res, c.Do("sendMediaGroup", req, &res)
}

func (c *Client) SendLocation(chatID int64, req *RequestSendLocation) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("sendLocation", req, &res)
}

func (c *Client) EditMessageLiveLocation(chatID int64, req *RequestEditMessageLiveLocation) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("editMessageLiveLocation", req, &res)
}

func (c *Client) StopMessageLiveLocation(chatID int64, req *RequestStopMessageLiveLocation) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("stopMessageLiveLocation", req, &res)
}

func (c *Client) SendVenue(chatID int64, req *RequestSendVenue) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("sendVenue", req, &res)
}

func (c *Client) SendChatAction(chatID int64, action ChatAction) error {
	req := &RequestSendChatAction{
		ChatID: chatID,
		Action: action,
	}
	return c.Do("sendChatAction", req, nil)
}

func (c *Client) GetFile(fileID string) (*File, error) {
	req := &RequestGetFile{
		FileID: fileID,
	}
	var res File
	return &res, c.Do("getFile", req, &res)
}

func (c *Client) GetFileLink(fileID string) (link string, err error) {
	file, err := c.GetFile(fileID)
	link = fmt.Sprintf("%s/file/bot%s/%s", c.endPoint, c.accessToken, file.FilePath)
	return link, err
}

func (c *Client) PinChatMessage(chatID int64, req *RequestPinChatMessage) error {
	req.ChatID = chatID
	return c.Do("pinChatMessage", req, nil)
}

func (c *Client) UnpinChatMessage(chatID, messageID int64) error {
	req := &RequestUnpinChatMessage{
		ChatID:    chatID,
		MessageID: messageID,
	}
	return c.Do("unpinChatMessage", req, nil)
}

func (c *Client) UnpinAllChatMessages(chatID int64) error {
	req := &RequestUnpinAllChatMessages{
		ChatID: chatID,
	}
	return c.Do("unpinAllChatMessages", req, nil)
}

func (c *Client) LeaveChat(chatID int64) error {
	req := &RequestLeaveChat{
		ChatID: chatID,
	}
	return c.Do("leaveChat", req, nil)
}

func (c *Client) GetChat(chatID int64) (*Chat, error) {
	req := &RequestGetChat{
		ChatID: chatID,
	}
	var res Chat
	return &res, c.Do("getChat", req, &res)
}

func (c *Client) EditMessageText(chatID int64, req *RequestEditMessageText) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("editMessageText", req, &res)
}

func (c *Client) EditMessageCaption(chatID int64, req *RequestEditMessageCaption) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("editMessageCaption", req, &res)
}

func (c *Client) EditMessageMedia(chatID int64, req *RequestEditMessageMedia) (*Message, error) {
	req.ChatID = chatID
	req.Media.SetInputMediaType()
	var res Message
	return &res, c.Do("editMessageMedia", req, &res)
}

func (c *Client) EditMessageReplyMarkup(chatID int64, req *RequestEditMessageReplyMarkup) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("editMessageReplyMarkup", req, &res)
}

func (c *Client) SendPoll(chatID int64, req *RequestSendPoll) (*Message, error) {
	req.ChatID = chatID
	var res Message
	return &res, c.Do("sendPoll", req, &res)
}

func (c *Client) StopPoll(chatID int64, req *RequestStopPoll) (*Poll, error) {
	req.ChatID = chatID
	var res Poll
	return &res, c.Do("stopPoll", req, &res)
}

func (c *Client) DeleteMessage(chatID, messageID int64) error {
	req := &RequestDeleteMessage{
		ChatID:    chatID,
		MessageID: messageID,
	}
	return c.Do("deleteMessage", req, nil)
}

func (c *Client) GetUpdates(req *RequestGetUpdates) ([]*Update, error) {
	var res []*Update
	return res, c.Do("getUpdates", req, &res)
}

func (c *Client) SetChatMenuButton(chatID int64, button *MenuButton) error {
	req := &RequestSetChatMenuButton{
		ChatID:     chatID,
		MenuButton: button,
	}
	return c.Do("setChatMenuButton", req, nil)
}

func (c *Client) GetChatMenuButton(chatID int64) (*MenuButton, error) {
	req := &RequestGetChatMenuButton{
		ChatID: chatID,
	}
	var res MenuButton
	return &res, c.Do("getChatMenuButton", req, &res)
}

func (c *Client) SendAnswerWebAppQuery(webAppQueryID string, inlineQueryResult interface{}) (*SentWebAppMessage, error) {
	req := &RequestAnswerWebAppQuery{
		WebAppQueryID: webAppQueryID,
		Result:        inlineQueryResult,
	}
	var res SentWebAppMessage
	return &res, c.Do("answerWebAppQuery", req, &res)
}

func (c *Client) SendCallbackQueryAnswer(callbackQueryID string, req *RequestCallbackQueryAnswer) error {
	if req == nil {
		req = new(RequestCallbackQueryAnswer)
	}
	req.CallbackQueryID = callbackQueryID
	return c.Do("answerCallbackQuery", req, nil)
}

func (c *Client) SetMyCommands(req *RequestSetMyCommands) error {
	return c.Do("setMyCommands", req, nil)
}

func (c *Client) SetChatCommands(chatID int64, commands []*BotCommand) error {
	return c.SetMyCommands(&RequestSetMyCommands{
		Commands: commands,
		Scope: &BotCommandScope{
			Type:   BotCommandScopeTypeChat,
			ChatID: chatID,
		},
	})
}

func (c *Client) DeleteMyCommands(req *RequestDeleteMyCommands) error {
	return c.Do("deleteMyCommands", req, nil)
}

func (c *Client) DeleteChatCommands(chatID int64) error {
	return c.DeleteMyCommands(&RequestDeleteMyCommands{
		Scope: &BotCommandScope{
			Type:   BotCommandScopeTypeChat,
			ChatID: chatID,
		},
	})
}

func (c *Client) GetMyCommands(req *RequestGetMyCommands) ([]*BotCommand, error) {
	var res []*BotCommand
	return res, c.Do("getMyCommands", req, &res)
}

func (c *Client) GetChatCommands(chatID int64) ([]*BotCommand, error) {
	return c.GetMyCommands(&RequestGetMyCommands{
		Scope: &BotCommandScope{
			Type:   BotCommandScopeTypeChat,
			ChatID: chatID,
		},
	})
}
