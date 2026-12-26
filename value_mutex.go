package tbot

import "sync"

type lockEntry struct {
	sync.Mutex
	refs int
}
type valueMutex struct {
	mx sync.Mutex
	x  map[int64]*lockEntry
}

func newValueMutex() *valueMutex { return &valueMutex{x: make(map[int64]*lockEntry)} }

func (vm *valueMutex) Lock(value int64) func() {
	vm.mx.Lock()
	e := vm.x[value]
	if e == nil {
		e = new(lockEntry)
		vm.x[value] = e
	}
	e.refs++ // Includes waiters so later callers cannot bypass them.
	vm.mx.Unlock()
	e.Lock()
	return func() {
		e.Unlock()
		vm.mx.Lock()
		e.refs--
		if e.refs == 0 {
			delete(vm.x, value)
		}
		vm.mx.Unlock()
	}
}
