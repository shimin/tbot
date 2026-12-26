package tbot

import (
	"io"
	"sync"
)

type Queue struct {
	storage QueueStorage
	handler BotHandler

	chatsWorkers map[int64]bool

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
	return len(q.chatsWorkers)
}

func (q *Queue) Stop() {
	q.mx.Lock()
	select {
	case <-q.done:
	default:
		close(q.done)
	}
	q.mx.Unlock()
	q.wg.Wait()
}

func (q *Queue) ServeUpdate(update *Update) error {
	if update == nil || update.Chat() == nil {
		return nil
	}
	q.mx.Lock()
	defer q.mx.Unlock()
	select {
	case <-q.done:
		return io.ErrClosedPipe
	default:
		chat := update.Chat()
		if err := q.storage.PushUpdate(chat.ID, update); err != nil {
			return err
		}
		q.scheduleLocked(chat.ID)
		return nil
	}
}

func (q *Queue) fetchUpdates() error {
	chats, err := q.storage.GetChats()
	if err != nil {
		return err
	}
	for _, id := range chats {
		q.mx.Lock()
		q.scheduleLocked(id)
		q.mx.Unlock()
	}
	return nil
}

func (q *Queue) scheduleLocked(chatID int64) {
	if _, ok := q.chatsWorkers[chatID]; !ok {
		q.wg.Add(1)
		q.chatsWorkers[chatID] = false
		go q.receiveUpdates(chatID)
	} else {
		q.chatsWorkers[chatID] = true
	}
}

func (q *Queue) receiveUpdates(chatID int64) {
	defer q.wg.Done()
	defer func() {
		q.mx.Lock()
		dirty := q.chatsWorkers[chatID]
		delete(q.chatsWorkers, chatID)
		select {
		case <-q.done:
		default:
			if dirty {
				q.scheduleLocked(chatID)
			}
		}
		q.mx.Unlock()
	}()

	for {
		select {
		case <-q.done:
			return
		default:
			q.mx.Lock()
			q.chatsWorkers[chatID] = false
			q.mx.Unlock()
			if err := q.receiveUpdate(chatID); err != nil {
				if err != errQueueNoUpdates {
					q.OnTBotError(err)
				}
				return
			}
		}
	}
}

func (q *Queue) receiveUpdate(chatID int64) error {
	update, err := q.storage.PeekUpdate(chatID)
	if err != nil {
		return err
	}
	if update == nil {
		return errQueueNoUpdates
	}

	if err = q.handler.ServeUpdate(update); err != nil {
		return err
	}

	if err = q.storage.PopUpdate(chatID); err != nil {
		return err
	}

	return nil
}
