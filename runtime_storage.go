package tbot

import "strconv"

type RuntimeStorage interface {
	GetCursor(userID int64) (*Cursor, error)
	PutCursor(userID int64, cursor *Cursor) error

	GetData(userID int64, key string) ([]byte, error)
	PutData(userID int64, key string, data []byte) error
	DelData(userID int64, key string) error
}

func newRuntimeMemoryStorage() RuntimeStorage {
	return &runtimeMemoryStorage{
		data:    make(map[string][]byte),
		cursors: make(map[int64]*Cursor),
	}
}

type runtimeMemoryStorage struct {
	data    map[string][]byte
	cursors map[int64]*Cursor
}

func (s *runtimeMemoryStorage) GetCursor(userID int64) (*Cursor, error) {
	return s.cursors[userID], nil
}

func (s *runtimeMemoryStorage) PutCursor(userID int64, cursor *Cursor) error {
	s.cursors[userID] = cursor
	return nil
}

func (s *runtimeMemoryStorage) getDataKey(userID int64, key string) string {
	return strconv.FormatInt(userID, 10) + ":" + key
}

func (s *runtimeMemoryStorage) GetData(userID int64, key string) ([]byte, error) {
	key = s.getDataKey(userID, key)
	return s.data[key], nil
}

func (s *runtimeMemoryStorage) PutData(userID int64, key string, data []byte) error {
	key = s.getDataKey(userID, key)
	s.data[key] = data
	return nil
}

func (s *runtimeMemoryStorage) DelData(userID int64, key string) error {
	key = s.getDataKey(userID, key)
	delete(s.data, key)
	return nil
}
