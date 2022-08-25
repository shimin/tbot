package tbot

import "sync"

func newMultiMutex() *multiMutex {
	return &multiMutex{
		x: make(map[Dialog]*sync.Mutex),
	}
}

type multiMutex struct {
	x  map[Dialog]*sync.Mutex
	mx sync.Mutex
}

func (mm *multiMutex) Lock(d Dialog) (unlock func()) {
	mm.mx.Lock()

	mx, ok := mm.x[d]
	if !ok {
		mx = new(sync.Mutex)
		mm.x[d] = mx
	}

	mm.mx.Unlock()

	mx.Lock()

	unlock = func() {
		mx.Unlock()

		mm.mx.Lock()
		delete(mm.x, d)
		mm.mx.Unlock()
	}

	return
}
