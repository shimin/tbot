package tbot

import (
	"context"
	"time"
)

type PollerHandler interface {
	ServeUpdate(*Update)

	GetLastUpdate() (int64, error)
	SetLastUpdate(id int64)

	OnPollError(err error)
}

func StartPoller(ctx context.Context, client *Client, handler PollerHandler) error {
	if ctx == nil {
		panic("context no set")
	}
	if client == nil {
		panic("client no set")
	}
	if handler == nil {
		panic("handler no set")
	}

	lastUpdate, err := handler.GetLastUpdate()
	if err != nil {
		return err
	}
	go startPollerListenUpdates(ctx, client, handler, lastUpdate)

	return nil
}

func startPollerListenUpdates(ctx context.Context, client *Client, handler PollerHandler, lastUpdate int64) {
	updateRequest := &RequestGetUpdates{Timeout: 10, Limit: 100}

	for ctx.Err() == nil {
		updateRequest.Offset = lastUpdate + 1

		updates, err := client.GetUpdates(updateRequest)
		if err != nil {
			handler.OnPollError(err)
			time.Sleep(time.Second * 3)
			continue
		}

		for _, u := range updates {
			if ctx.Err() != nil {
				break
			}
			if u.UpdateID > lastUpdate {
				lastUpdate = u.UpdateID
				handler.SetLastUpdate(lastUpdate)
			}
			handler.ServeUpdate(u)
		}
	}
}
