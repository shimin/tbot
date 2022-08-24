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

func (mm *multiMutex) Lock(value int64) (unlock func()) {
	mm.mx.Lock()

	mx, ok := mm.x[value]
	if !ok {
		mx = new(sync.Mutex)
		mm.x[value] = mx
	}

	mm.mx.Unlock()

	mx.Lock()

	unlock = func() {
		mx.Unlock()

		mm.mx.Lock()
		delete(mm.x, value)
		mm.mx.Unlock()
	}

	return
}
