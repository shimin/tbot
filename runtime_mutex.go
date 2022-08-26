package tbot

import "sync"

func newMultiMutex() *multiMutex {
	return &multiMutex{
		x: make(map[int64]*sync.Mutex),
	}
}

type multiMutex struct {
	x  map[int64]*sync.Mutex
	mx sync.Mutex
}

func (mm *multiMutex) Lock(chatID int64) (unlock func()) {
	mm.mx.Lock()

	mx, ok := mm.x[chatID]
	if !ok {
		mx = new(sync.Mutex)
		mm.x[chatID] = mx
	}

	mm.mx.Unlock()

	mx.Lock()

	unlock = func() {
		mx.Unlock()

		mm.mx.Lock()
		delete(mm.x, chatID)
		mm.mx.Unlock()
	}

	return
}
