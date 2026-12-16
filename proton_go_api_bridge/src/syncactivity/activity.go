package syncactivity

import (
	"log/slog"
	"sync"
)

var (
	mu        sync.Mutex
	active    int
	listeners = make(map[uint32]func(bool))
)

func Begin() { change(1) }

func End() { change(-1) }

func change(delta int) {
	mu.Lock()
	defer mu.Unlock()

	if delta < 0 && active == 0 {
		slog.Warn("Ignoring unmatched sync activity release")
		return
	}

	wasActive := active > 0
	active += delta
	isActive := active > 0
	if isActive != wasActive {
		for _, listener := range listeners {
			listener(isActive)
		}
	}
}

// Register sends the initial state in order with the subsequent changes.
// Listeners must return promptly and must not call back into this package.
func Register(id uint32, listener func(bool)) {
	mu.Lock()
	defer mu.Unlock()
	listeners[id] = listener
	listener(active > 0)
}

func Unregister(id uint32) {
	mu.Lock()
	defer mu.Unlock()
	delete(listeners, id)
}
