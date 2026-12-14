package store

import (
	"context"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watch emits one event after .hackafarm changes, debounced by 100ms.
func (s *Store) Watch(ctx context.Context) (<-chan struct{}, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := w.Add(s.Dir()); err != nil {
		w.Close()
		return nil, err
	}
	out := make(chan struct{}, 8)
	go func() {
		defer close(out)
		defer w.Close()
		var timer *time.Timer
		var ch <-chan time.Time
		pending := false
		for {
			select {
			case <-ctx.Done():
				if timer != nil {
					timer.Stop()
				}
				return
			case _, ok := <-w.Events:
				if !ok {
					return
				}
				if timer != nil {
					timer.Stop()
				}
				timer = time.NewTimer(100 * time.Millisecond)
				ch = timer.C
				pending = true
			case _, ok := <-w.Errors:
				if !ok {
					return
				}
			case <-ch:
				if pending {
					select {
					case out <- struct{}{}:
					default:
					}
					pending = false
					ch = nil
				}
			}
		}
	}()
	return out, nil
}
