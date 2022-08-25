package tbot

import (
	"io"
	"sync"
)

type Queue struct {
	storage QueueStorage
	handler BotHandler

	usersWorkers map[Dialog]struct{}

	done chan struct{}

	mx sync.Mutex
	wg sync.WaitGroup
}

func (q *Queue) OnTBotError(err error) {
	q.handler.OnTBotError(err)
}

func (q *Queue) WorkersCount() int {
	q.mx.Lock()
	defer q.mx.Unlock()
	return len(q.usersWorkers)
}

func (q *Queue) Stop() {
	close(q.done)
	q.wg.Wait()
}

func (q *Queue) ServeUpdate(update *Update) error {
	select {
	case <-q.done:
		return io.ErrClosedPipe
	default:
		uc := update.Dialog()
		if err := q.storage.PushUpdate(uc, update); err != nil {
			return err
		}
		q.checkUpdate(uc)
		return nil
	}
}

func (q *Queue) fetchUpdates() error {
	updates, err := q.storage.PeekUpdates()
	if err != nil {
		return err
	}
	for _, update := range updates {
		q.checkUpdate(update.Dialog())
	}
	return nil
}

func (q *Queue) checkUpdate(uc Dialog) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if _, ok := q.usersWorkers[uc]; !ok {
		q.wg.Add(1)
		q.usersWorkers[uc] = struct{}{}
		go q.receiveUpdates(uc)
	}
}

func (q *Queue) receiveUpdates(uc Dialog) {
	defer q.wg.Done()
	defer func() {
		q.mx.Lock()
		delete(q.usersWorkers, uc)
		q.mx.Unlock()
	}()

	for {
		select {
		case <-q.done:
			return
		default:
			if err := q.receiveUpdate(uc); err != nil {
				if err != errQueueNoUpdates {
					q.OnTBotError(err)
				}
				return
			}
		}
	}
}

func (q *Queue) receiveUpdate(uc Dialog) error {
	update, err := q.storage.PeekUpdate(uc)
	if err != nil {
		return err
	}
	if update == nil {
		return errQueueNoUpdates
	}

	if err = q.handler.ServeUpdate(update); err != nil {
		return err
	}

	if err = q.storage.PopUpdate(uc); err != nil {
		return err
	}

	return nil
}
