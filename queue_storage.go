package tbot

import "sync"

type QueueStorage interface {
	PeekUpdates() ([]*Update, error)

	PeekUpdate(userId int64) (*Update, error)
	PopUpdate(userId int64, u *Update) error

	PushUpdate(userID int64, u *Update) error
}

func newQueueMemoryStorage() QueueStorage {
	return &QueueMemoryStorage{
		updatesByUsers: make(map[int64][]*Update),
	}
}

type QueueMemoryStorage struct {
	mx sync.Mutex

	updatesByUsers map[int64][]*Update
}

func (s *QueueMemoryStorage) PeekUpdates() ([]*Update, error) {
	return []*Update{}, nil
}

func (s *QueueMemoryStorage) PeekUpdate(userID int64) (*Update, error) {
	s.mx.Lock()
	defer s.mx.Unlock()
	if updates := s.updatesByUsers[userID]; len(updates) > 0 {
		return updates[0], nil
	}
	return nil, nil
}

func (s *QueueMemoryStorage) PopUpdate(userID int64, u *Update) error {
	s.mx.Lock()
	defer s.mx.Unlock()
	if updates, ok := s.updatesByUsers[userID]; ok {
		updates = updates[1:]
		s.updatesByUsers[userID] = updates
		if len(updates) == 0 {
			delete(s.updatesByUsers, userID)
		}
	}
	return nil
}

func (s *QueueMemoryStorage) PushUpdate(userID int64, u *Update) error {
	s.mx.Lock()
	defer s.mx.Unlock()
	if updates, ok := s.updatesByUsers[userID]; ok {
		s.updatesByUsers[userID] = append(updates, u)
	} else {
		s.updatesByUsers[userID] = []*Update{u}
	}
	return nil
}
