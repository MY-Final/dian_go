package dispatch

import (
	"context"
	"sync"
)

type Item struct {
	Key   string
	Value any
}

type Handler func(Item)

type Dispatcher struct {
	ctx      context.Context
	cancel   context.CancelFunc
	capacity int
	handler  Handler

	mu     sync.Mutex
	queues map[string]*queue
	wg     sync.WaitGroup
}

type queue struct{ items chan Item }

func New(parent context.Context, capacity int, handler Handler) *Dispatcher {
	if capacity < 1 {
		capacity = 1
	}
	ctx, cancel := context.WithCancel(parent)
	return &Dispatcher{ctx: ctx, cancel: cancel, capacity: capacity, handler: handler, queues: make(map[string]*queue)}
}

func (d *Dispatcher) Submit(ctx context.Context, key string, value any) error {
	d.mu.Lock()
	q := d.queues[key]
	if q == nil {
		q = &queue{items: make(chan Item, d.capacity)}
		d.queues[key] = q
		d.wg.Add(1)
		go d.run(q)
	}
	d.mu.Unlock()
	select {
	case q.items <- Item{Key: key, Value: value}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-d.ctx.Done():
		return d.ctx.Err()
	}
}

func (d *Dispatcher) run(q *queue) {
	defer d.wg.Done()
	for {
		select {
		case <-d.ctx.Done():
			return
		case item := <-q.items:
			d.handler(item)
		}
	}
}

func (d *Dispatcher) Close() {
	d.cancel()
	d.wg.Wait()
}
