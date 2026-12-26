package tbot

import (
	"context"
	"errors"
	"time"
)

type Poller struct {
	ctx    context.Context
	cancel context.CancelFunc
	stop   chan struct{}

	client BotClient

	storage PollerStorage
	handler BotHandler

	pollLimit   int64
	pollTimeout time.Duration
	failTimeout time.Duration
}

func (p *Poller) start() error {
	lastUpdate, err := p.storage.GetLastUpdate()
	if err != nil {
		return err
	}

	parent := context.Background()
	if c, ok := p.client.(*Client); ok {
		parent = c.ctx
	}
	p.ctx, p.cancel = context.WithCancel(parent)
	go p.startListenUpdates(lastUpdate)

	return nil
}

func (p *Poller) Stop() {
	p.cancel()
	<-p.stop
}

func (p *Poller) startListenUpdates(lastUpdate int64) {
	defer close(p.stop)

	updateRequest := &RequestGetUpdates{
		Timeout: int64(p.pollTimeout / time.Second),
		Limit:   p.pollLimit,
	}

	for p.ctx.Err() == nil {
		updateRequest.Offset = lastUpdate + 1

		var updates []*Update
		var err error
		if c, ok := p.client.(*Client); ok {
			err = c.do(p.ctx, "getUpdates", updateRequest, &updates)
		} else {
			updates, err = p.client.GetUpdates(updateRequest)
		}
		if err != nil {
			if errors.Is(err, context.Canceled) {
				break
			}
			p.handler.OnTBotError(err)
			p.wait(err)
			continue
		}

		for _, u := range updates {
			if p.ctx.Err() != nil {
				break
			}
			if u == nil || u.ID <= lastUpdate {
				continue
			}
			if err = p.handler.ServeUpdate(u); err != nil {
				p.handler.OnTBotError(err)
				p.wait(err)
				break
			}
			if u.ID > lastUpdate {
				for {
					if p.ctx.Err() != nil {
						return
					}
					if err = p.storage.PutLastUpdate(u.ID); err == nil {
						lastUpdate = u.ID
						break
					}
					p.handler.OnTBotError(err)
					p.wait(err)
				}
			}
		}
	}
}

func (p *Poller) wait(err error) {
	delay := p.failTimeout
	var api *ErrClient
	if errors.As(err, &api) && time.Duration(api.RetryAfter)*time.Second > delay {
		delay = time.Duration(api.RetryAfter) * time.Second
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-p.ctx.Done():
	}
}
