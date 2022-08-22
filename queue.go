package tbot

import (
	"io"
	"sync"
)

type QueueHandler interface {
	ServeUpdate(userID int64, u *Update)
	OnTBotError(error)
}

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
		q.processUpdate(user.ID, update)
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
		q.processUpdate(user.ID, update)
	}
	return nil
}

func (q *Queue) processUpdate(userID int64, update *Update) {
	q.mx.Lock()
	defer q.mx.Unlock()
	if _, ok := q.usersWorkers[userID]; !ok {
		q.wg.Add(1)
		q.usersWorkers[userID] = struct{}{}
		go q.serveUpdate(userID, update)
	}
}

func (q *Queue) serveUpdate(userID int64, update *Update) {
	defer q.wg.Done()
	defer func() {
		q.mx.Lock()
		delete(q.usersWorkers, userID)
		q.mx.Unlock()
	}()

	for update != nil {
		q.handler.ServeUpdate(userID, update)

		err := q.storage.PopUpdate(userID, update)
		if err == nil {
			select {
			case <-q.done:
				return
			default:
				update, err = q.storage.PeekUpdate(userID)
			}
		}
		if err != nil {
			q.handler.OnTBotError(err)
		}
	}
}
