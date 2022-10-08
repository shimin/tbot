package tbot

import "fmt"

func (c *Client) GetMe() (*User, error) {
	var res User
	return &res, c.Do("getMe", nil, &res)
}

func (c *Client) SendInvoice(req *RequestSendInvoice) (*Message, error) {
	var res Message
	return &res, c.Do("sendInvoice", req, &res)
}

func (c *Client) SendMessage(req *RequestSendMessage) (*Message, error) {
	var res Message
	return &res, c.Do("sendMessage", req, &res)
}

func (c *Client) ForwardMessage(req *RequestForwardMessage) (*Message, error) {
	var res Message
	return &res, c.Do("forwardMessage", req, &res)
}

func (c *Client) SendPhoto(req *RequestSendPhoto) (*Message, error) {
	// may be with files
	var res Message
	return &res, c.Do("sendPhoto", req, &res)
}

func (c *Client) SendAudio(req *RequestSendAudio) (*Message, error) {
	// may be with files
	var res Message
	return &res, c.Do("sendAudio", req, &res)
}

func (c *Client) SendDocument(req *RequestSendDocument) (*Message, error) {
	// may be with files
	var res Message
	return &res, c.Do("sendDocument", req, &res)
}

func (c *Client) SendVideo(req *RequestSendVideo) (*Message, error) {
	// may be with files
	var res Message
	return &res, c.Do("sendVideo", req, &res)
}

func (c *Client) SendMediaGroup(req *RequestSendMediaGroup) ([]*Message, error) {
	for _, item := range req.Media {
		item.SetInputMediaType()
	}
	var res []*Message
	return res, c.Do("sendMediaGroup", req, &res)
}

func (c *Client) SendLocation(req *RequestSendLocation) (*Message, error) {
	var res Message
	return &res, c.Do("sendLocation", req, &res)
}

func (c *Client) EditMessageLiveLocation(req *RequestEditMessageLiveLocation) (*Message, error) {
	var res Message
	return &res, c.Do("editMessageLiveLocation", req, &res)
}

func (c *Client) StopMessageLiveLocation(req *RequestStopMessageLiveLocation) (*Message, error) {
	var res Message
	return &res, c.Do("stopMessageLiveLocation", req, &res)
}

func (c *Client) SendVenue(req *RequestSendVenue) (*Message, error) {
	var res Message
	return &res, c.Do("sendVenue", req, &res)
}

func (c *Client) SendChatAction(req *RequestSendChatAction) error {
	return c.Do("sendChatAction", req, nil)
}

func (c *Client) GetFile(req *RequestGetFile) (*File, error) {
	var res File
	return &res, c.Do("getFile", req, &res)
}

func (c *Client) GetFileLink(req *RequestGetFile) (link string, err error) {
	file, err := c.GetFile(req)
	link = fmt.Sprintf("%s/file/bot%s/%s", c.endPoint, c.accessToken, file.FilePath)
	return link, err
}

func (c *Client) PinChatMessage(req *RequestPinChatMessage) error {
	return c.Do("pinChatMessage", req, nil)
}

func (c *Client) UnpinChatMessage(req *RequestUnpinChatMessage) error {
	return c.Do("unpinChatMessage", req, nil)
}

func (c *Client) UnpinAllChatMessages(req *RequestUnpinAllChatMessages) error {
	return c.Do("unpinAllChatMessages", req, nil)
}

func (c *Client) EditMessageText(req *RequestEditMessageText) (*Message, error) {
	var res Message
	return &res, c.Do("editMessageText", req, &res)
}

func (c *Client) EditMessageCaption(req *RequestEditMessageCaption) (*Message, error) {
	var res Message
	return &res, c.Do("editMessageCaption", req, &res)
}

func (c *Client) EditMessageMedia(req *RequestEditMessageMedia) (*Message, error) {
	req.Media.SetInputMediaType()
	var res Message
	return &res, c.Do("editMessageMedia", req, &res)
}

func (c *Client) EditMessageReplyMarkup(req *RequestEditMessageReplyMarkup) (*Message, error) {
	var res Message
	return &res, c.Do("editMessageReplyMarkup", req, &res)
}

func (c *Client) SendPoll(req *RequestSendPoll) (*Message, error) {
	var res Message
	return &res, c.Do("sendPoll", req, &res)
}

func (c *Client) StopPoll(req *RequestStopPoll) (*Poll, error) {
	var res Poll
	return &res, c.Do("stopPoll", req, &res)
}

func (c *Client) DeleteMessage(req *RequestDeleteMessage) error {
	return c.Do("deleteMessage", req, nil)
}

func (c *Client) GetUpdates(req *RequestGetUpdates) ([]*Update, error) {
	var res []*Update
	return res, c.Do("getUpdates", req, &res)
}

func (c *Client) SetChatMenuButton(req *RequestSetChatMenuButton) error {
	return c.Do("setChatMenuButton", req, nil)
}

func (c *Client) GetChatMenuButton(req *RequestGetChatMenuButton) (*MenuButton, error) {
	var res MenuButton
	return &res, c.Do("getChatMenuButton", req, &res)
}

func (c *Client) SendAnswerWebAppQuery(req *RequestAnswerWebAppQuery) (*SentWebAppMessage, error) {
	var res SentWebAppMessage
	return &res, c.Do("answerWebAppQuery", req, &res)
}

func (c *Client) SendCallbackQueryAnswer(req *RequestCallbackQueryAnswer) error {
	return c.Do("answerCallbackQuery", req, nil)
}

func (c *Client) SetCommands(req *RequestSetCommands) error {
	return c.Do("setMyCommands", req, nil)
}

func (c *Client) DeleteCommands(req *RequestDeleteCommands) error {
	return c.Do("deleteMyCommands", req, nil)
}

func (c *Client) GetCommands(req *RequestGetCommands) ([]*BotCommand, error) {
	var res []*BotCommand
	return res, c.Do("getMyCommands", req, &res)
}

func (c *Client) LeaveChat(req *RequestLeaveChat) error {
	return c.Do("leaveChat", req, nil)
}

func (c *Client) GetChat(req *RequestGetChat) (*Chat, error) {
	var res Chat
	return &res, c.Do("getChat", req, &res)
}

func (c *Client) GetChatAdministrators(req *RequestGetChatAdministrators) ([]*ChatMember, error) {
	var res []*ChatMember
	return res, c.Do("getChatAdministrators", req, &res)
}

func (c *Client) GetChatMemberCount(req *RequestGetChatMemberCount) (int, error) {
	var res int
	return res, c.Do("getChatMemberCount", req, &res)
}

func (c *Client) GetChatMember(req *RequestGetChatMember) (*ChatMember, error) {
	var res ChatMember
	return &res, c.Do("getChatMember", req, &res)
}

func (c *Client) GetUserProfilePhotos(req *RequestGetUserProfilePhotos) (UserProfilePhotos, error) {
	var res UserProfilePhotos
	return res, c.Do("getUserProfilePhotos", req, &res)
}
