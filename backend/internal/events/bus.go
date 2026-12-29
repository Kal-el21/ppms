package events

import "sync"

type Event struct {
	Name string
	Data interface{}
}

type Handler func(Event)

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

func NewBus() *Bus {
	return &Bus{
		handlers: make(map[string][]Handler),
	}
}

func (b *Bus) Subscribe(eventName string, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventName] = append(b.handlers[eventName], handler)
}

// PublishAndWait menjalankan handler sampai selesai sebelum kembali, untuk perubahan yang harus
// sudah terlihat saat respons dikirim.
func (b *Bus) PublishAndWait(event Event) {
	b.mu.RLock()
	handlers := b.handlers[event.Name]
	b.mu.RUnlock()
	for _, handler := range handlers {
		handler(event)
	}
}

func (b *Bus) Publish(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, handler := range b.handlers[event.Name] {
		go handler(event)
	}
}
