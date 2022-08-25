package tbot

type RuntimeStorage interface {
	GetCursor(Dialog) (*Cursor, error)
	PutCursor(*Cursor) error

	GetData(d Dialog, key string) ([]byte, error)
	PutData(d Dialog, key string, data []byte) error
	DelData(d Dialog, key string) error
}

func newRuntimeMemoryStorage() RuntimeStorage {
	return &runtimeMemoryStorage{
		data:    make(map[runtimeMemoryDataKey][]byte),
		cursors: make(map[Dialog]*Cursor),
	}
}

type runtimeMemoryStorage struct {
	data    map[runtimeMemoryDataKey][]byte
	cursors map[Dialog]*Cursor
}

type runtimeMemoryDataKey struct {
	Dialog
	Key string
}

func (s *runtimeMemoryStorage) GetCursor(d Dialog) (*Cursor, error) {
	return s.cursors[d], nil
}

func (s *runtimeMemoryStorage) PutCursor(cursor *Cursor) error {
	s.cursors[cursor.Dialog] = cursor
	return nil
}

func (s *runtimeMemoryStorage) GetData(d Dialog, key string) ([]byte, error) {
	return s.data[newRuntimeMemoryDataKey(d, key)], nil
}

func (s *runtimeMemoryStorage) PutData(d Dialog, key string, data []byte) error {
	s.data[newRuntimeMemoryDataKey(d, key)] = data
	return nil
}

func (s *runtimeMemoryStorage) DelData(d Dialog, key string) error {
	delete(s.data, newRuntimeMemoryDataKey(d, key))
	return nil
}

func newRuntimeMemoryDataKey(d Dialog, key string) runtimeMemoryDataKey {
	return runtimeMemoryDataKey{Dialog: d, Key: key}
}
