package tbot

import "time"

type PollerHandler interface {
	ServeUpdate(*Update) error

	GetLastUpdate() (int64, error)
	PutLastUpdate(id int64)

	OnPollError(err error)
}

type Poller struct {
	done bool

	FailTimeout time.Duration
}

func StartPoller(client *Client, handler PollerHandler) (*Poller, error) {
	if client == nil {
		panic("client no set")
	}
	if handler == nil {
		panic("handler no set")
	}

	lastUpdate, err := handler.GetLastUpdate()
	if err != nil {
		return nil, err
	}

	poller := &Poller{
		FailTimeout: time.Second * 3,
	}

	go poller.startListenUpdates(client, handler, lastUpdate)

	return poller, nil
}

func (p *Poller) Stop() {
	p.done = true
}

func (p *Poller) startListenUpdates(client *Client, handler PollerHandler, lastUpdate int64) {
	updateRequest := &RequestGetUpdates{Timeout: 10, Limit: 100}

	for !p.done {
		updateRequest.Offset = lastUpdate + 1

		updates, err := client.GetUpdates(updateRequest)
		if err != nil {
			handler.OnPollError(err)
			time.Sleep(p.FailTimeout)
			continue
		}

		for _, u := range updates {
			if p.done {
				break
			}
			if err = handler.ServeUpdate(u); err != nil {
				handler.OnPollError(err)
				time.Sleep(p.FailTimeout)
				break
			}
			if u.UpdateID > lastUpdate {
				lastUpdate = u.UpdateID
				handler.PutLastUpdate(lastUpdate)
			}
		}
	}
}
