package typing

import (
	"errors"
	"sync"
)

const TextReceivedEvent = "typing:text-received"

var ErrNotReady = errors.New("typing receiver is not ready")

type TextReceiver interface {
	Receive(text string) error
}

type Receiver struct {
	mu      sync.RWMutex
	deliver func(text string) error
}

func NewReceiver() *Receiver {
	return &Receiver{}
}

func (r *Receiver) SetDeliverer(deliver func(text string) error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deliver = deliver
}

func (r *Receiver) Receive(text string) error {
	r.mu.RLock()
	deliver := r.deliver
	r.mu.RUnlock()
	if deliver == nil {
		return ErrNotReady
	}
	return deliver(text)
}
