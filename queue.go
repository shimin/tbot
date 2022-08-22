package tbot

import (
	"errors"
	"io"
	"sync"
)

type QueueHandler interface {
	ServeUpdate(*Update) error
	OnTBotError(error)
}

var errNoUpdates = errors.New("no updates")

type Queue struct {
	storage QueueStorage
	handler QueueHandler

	usersWorkers map[int64]struct{}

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
		user := update.FromUser()
		if err := q.storage.PushUpdate(user.ID, update); err != nil {
			return err
		}
		q.checkUpdate(user.ID)
		return nil
	}
}

func (q *Queue) fetchUpdates() error {
	updates, err := q.storage.PeekUpdates()
	if err != nil {
		return err
	}
	for _, update := range updates {
		user := update.FromUser()
		q.checkUpdate(user.ID)
	}
	return nil
}

func (q *Queue) checkUpdate(userID int64) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if _, ok := q.usersWorkers[userID]; !ok {
		q.wg.Add(1)
		q.usersWorkers[userID] = struct{}{}
		go q.receiveUpdates(userID)
	}
}

func (q *Queue) receiveUpdates(userID int64) {
	defer q.wg.Done()
	defer func() {
		q.mx.Lock()
		delete(q.usersWorkers, userID)
		q.mx.Unlock()
	}()

	for {
		select {
		case <-q.done:
			return
		default:
			if err := q.receiveUpdate(userID); err != nil {
				if err != errNoUpdates {
					q.OnTBotError(err)
				}
				return
			}
		}
	}
}

func (q *Queue) receiveUpdate(userID int64) error {
	update, err := q.storage.PeekUpdate(userID)
	if err != nil {
		return err
	}
	if update == nil {
		return errNoUpdates
	}

	if err = q.handler.ServeUpdate(update); err != nil {
		return err
	}

	if err = q.storage.PopUpdate(userID, update); err != nil {
		return err
	}

	return nil
}
