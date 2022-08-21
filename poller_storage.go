package tbot

type PollerStorage interface {
	GetLastPollUpdate() (int64, error)
	PutLastPollUpdate(id int64)
}

func newPollerEmptyStorage() PollerStorage {
	return new(pollerEmptyStorage)
}

type pollerEmptyStorage struct{}

func (s *pollerEmptyStorage) GetLastPollUpdate() (int64, error) { return 0, nil }

func (s *pollerEmptyStorage) PutLastPollUpdate(id int64) {}
