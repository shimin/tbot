package tbot

import "time"

type PollerStorage interface {
	GetLastUpdate() (int64, error)
	PutLastUpdate(id int64)
}

type PollerHandler interface {
	ServeUpdate(*Update) error
	OnPollError(err error)
}

type Poller struct {
	done bool

	client *Client

	storage PollerStorage
	handler PollerHandler

	pollLimit   int64
	pollTimeout time.Duration
	failTimeout time.Duration
}

func (p *Poller) start() error {
	lastUpdate, err := p.storage.GetLastUpdate()
	if err != nil {
		return err
	}

	go p.startListenUpdates(lastUpdate)

	return nil
}

func (p *Poller) Stop() {
	p.done = true
}

func (p *Poller) startListenUpdates(lastUpdate int64) {
	updateRequest := &RequestGetUpdates{Timeout: 10, Limit: p.pollLimit}

	for !p.done {
		updateRequest.Offset = lastUpdate + 1

		updates, err := p.client.GetUpdates(updateRequest)
		if err != nil {
			p.handler.OnPollError(err)
			time.Sleep(p.failTimeout)
			continue
		}

		for _, u := range updates {
			if p.done {
				break
			}
			if err = p.handler.ServeUpdate(u); err != nil {
				p.handler.OnPollError(err)
				time.Sleep(p.failTimeout)
				break
			}
			if u.UpdateID > lastUpdate {
				lastUpdate = u.UpdateID
				p.storage.PutLastUpdate(lastUpdate)
			}
		}
	}
}
