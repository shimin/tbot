package tbot

import (
	"gitlab.com/knopkalab/tbot/dto"
)

func (c *Client) GetMe() (*dto.User, error) {
	var res dto.User
	return &res, c.Do("getMe", nil, &res)
}

func (c *Client) SendInvoice(req *dto.RequestSendInvoice) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("sendInvoice", req, &res)
}

func (c *Client) SendMessage(req *dto.RequestSendMessage) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("sendMessage", req, &res)
}

func (c *Client) ForwardMessage(req *dto.RequestForwardMessage) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("forwardMessage", req, &res)
}

func (c *Client) SendPhoto(req *dto.RequestSendPhoto) (*dto.Message, error) {
	// may be with files
	var res dto.Message
	return &res, c.Do("sendPhoto", req, &res)
}

func (c *Client) SendAudio(req *dto.RequestSendAudio) (*dto.Message, error) {
	// may be with files
	var res dto.Message
	return &res, c.Do("sendAudio", req, &res)
}

func (c *Client) SendDocument(req *dto.RequestSendDocument) (*dto.Message, error) {
	// may be with files
	var res dto.Message
	return &res, c.Do("sendDocument", req, &res)
}

func (c *Client) SendVideo(req *dto.RequestSendVideo) (*dto.Message, error) {
	// may be with files
	var res dto.Message
	return &res, c.Do("sendVideo", req, &res)
}

func (c *Client) SendMediaGroup(req *dto.RequestSendMediaGroup) ([]*dto.Message, error) {
	var res []*dto.Message
	return res, c.Do("sendMediaGroup", req, &res)
}

func (c *Client) SendLocation(req *dto.RequestSendLocation) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("sendLocation", req, &res)
}

func (c *Client) EditMessageLiveLocation(req *dto.RequestEditMessageLiveLocation) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("editMessageLiveLocation", req, &res)
}

func (c *Client) StopMessageLiveLocation(req *dto.RequestStopMessageLiveLocation) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("stopMessageLiveLocation", req, &res)
}

func (c *Client) SendVenue(req *dto.RequestSendVenue) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("sendVenue", req, &res)
}

func (c *Client) SendChatAction(req *dto.RequestSendChatAction) error {
	return c.Do("sendChatAction", req, nil)
}

func (c *Client) GetFile(req *dto.RequestGetFile) (*dto.File, error) {
	var res dto.File
	return &res, c.Do("getFile", req, &res)
}

func (c *Client) PinChatMessage(req *dto.RequestPinChatMessage) error {
	return c.Do("pinChatMessage", req, nil)
}

func (c *Client) UnpinChatMessage(req *dto.RequestUnpinChatMessage) error {
	return c.Do("unpinChatMessage", req, nil)
}

func (c *Client) UnpinAllChatMessages(req *dto.RequestUnpinAllChatMessages) error {
	return c.Do("unpinAllChatMessages", req, nil)
}

func (c *Client) LeaveChat(req *dto.RequestLeaveChat) error {
	return c.Do("leaveChat", req, nil)
}

func (c *Client) GetChat(req *dto.RequestGetChat) (*dto.Chat, error) {
	var res dto.Chat
	return &res, c.Do("getChat", req, &res)
}

func (c *Client) EditMessageText(req *dto.RequestEditMessageText) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("editMessageText", req, &res)
}

func (c *Client) EditMessageCaption(req *dto.RequestEditMessageCaption) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("editMessageCaption", req, &res)
}

func (c *Client) SendPoll(req *dto.RequestSendPoll) (*dto.Message, error) {
	var res dto.Message
	return &res, c.Do("sendPoll", req, &res)
}

func (c *Client) StopPoll(req *dto.RequestStopPoll) (*dto.Poll, error) {
	var res dto.Poll
	return &res, c.Do("stopPoll", req, &res)
}

func (c *Client) DeleteMessage(req *dto.RequestDeleteMessage) error {
	return c.Do("deleteMessage", req, nil)
}

func (c *Client) GetUpdates(req *dto.RequestGetUpdates) ([]*dto.Update, error) {
	var res []*dto.Update
	return res, c.Do("getUpdates", req, &res)
}

func (c *Client) SetChatMenuButton(req *dto.RequestSetChatMenuButton) error {
	return c.Do("setChatMenuButton", req, nil)
}

func (c *Client) GetChatMenuButton(req *dto.RequestGetChatMenuButton) (dto.AnswerMenuButton, error) {
	var res dto.AnswerMenuButton
	return res, c.Do("getChatMenuButton", req, &res)
}
