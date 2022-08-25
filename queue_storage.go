package tbot

import "sync"

type QueueStorage interface {
	PeekUpdates() ([]*Update, error)

	PeekUpdate(Dialog) (*Update, error)
	PopUpdate(Dialog) error

	PushUpdate(d Dialog, u *Update) error
}

func newQueueMemoryStorage() QueueStorage {
	return &QueueMemoryStorage{
		updatesByUsers: make(map[Dialog][]*Update),
	}
}

type QueueMemoryStorage struct {
	mx sync.Mutex

	updatesByUsers map[Dialog][]*Update
}

func (s *QueueMemoryStorage) PeekUpdates() ([]*Update, error) {
	return []*Update{}, nil
}

func (s *QueueMemoryStorage) PeekUpdate(d Dialog) (*Update, error) {
	s.mx.Lock()
	defer s.mx.Unlock()
	if updates := s.updatesByUsers[d]; len(updates) > 0 {
		return updates[0], nil
	}
	return nil, nil
}

func (s *QueueMemoryStorage) PopUpdate(d Dialog) error {
	s.mx.Lock()
	defer s.mx.Unlock()
	if updates, ok := s.updatesByUsers[d]; ok {
		updates = updates[1:]
		s.updatesByUsers[d] = updates
		if len(updates) == 0 {
			delete(s.updatesByUsers, d)
		}
	}
	return nil
}

func (s *QueueMemoryStorage) PushUpdate(d Dialog, u *Update) error {
	s.mx.Lock()
	defer s.mx.Unlock()
	if updates, ok := s.updatesByUsers[d]; ok {
		s.updatesByUsers[d] = append(updates, u)
	} else {
		s.updatesByUsers[d] = []*Update{u}
	}
	return nil
}
