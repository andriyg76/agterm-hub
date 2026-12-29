package summary

import (
	"context"
	"errors"
	"sync"
	"time"

	log "github.com/go-pkgz/lgr"
)

// worker has things told one after another, each once.
type worker[K comparable] struct {
	about string
	tell  func(ctx context.Context, input any) (string, error)
	wake  chan struct{}

	mu    sync.Mutex
	known map[K]*told
	queue []K
}

// told is what is known about one thing.
type told struct {
	said  *string // nil until it was told, "" when that failed
	input any     // until it was told
	asked time.Time
}

func newWorker[K comparable](about string, tell func(context.Context, any) (string, error)) *worker[K] {
	return &worker[K]{about: about, tell: tell, wake: make(chan struct{}, 1), known: map[K]*told{}}
}

// want is what is known about a thing, nil until it was told. input makes what is told about, for a new one alone.
func (w *worker[K]) want(key K, input func() any) *string {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := time.Now()
	if t := w.known[key]; t != nil {
		t.asked = now
		return t.said
	}
	for k, t := range w.known {
		if t.said != nil && now.Sub(t.asked) > keptFor {
			delete(w.known, k)
		}
	}
	w.known[key] = &told{input: input(), asked: now}
	w.queue = append(w.queue, key)
	select {
	case w.wake <- struct{}{}:
	default:
	}
	return nil
}

func (w *worker[K]) run(ctx context.Context) {
	for ctx.Err() == nil {
		key, input, ok := w.next()
		if !ok {
			select {
			case <-ctx.Done():
			case <-w.wake:
			}
			continue
		}
		said, err := w.tell(ctx, input)
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, errOff) {
			w.forget(key)
			continue
		}
		if err != nil {
			log.Printf("[WARN] no summary of a %s: %v", w.about, err)
			said = ""
		}
		w.keep(key, said)
	}
}

func (w *worker[K]) next() (key K, input any, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.queue) == 0 {
		return key, nil, false
	}
	key, w.queue = w.queue[0], w.queue[1:]
	return key, w.known[key].input, true
}

func (w *worker[K]) keep(key K, said string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	t := w.known[key]
	t.said, t.input = &said, nil
}

// forget has a thing told when somebody wants it again.
func (w *worker[K]) forget(key K) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.known, key)
}
