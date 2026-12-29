package summary

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWorker_ForgetsWhatNobodyLooksAt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := map[string]int{}
		w := newWorker[string]("thing", func(_ context.Context, input any) (string, error) {
			calls[input.(string)]++
			return "fine", nil
		})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go w.run(ctx)
		look := func(key string) *string {
			res := w.want(key, func() any { return key })
			synctest.Wait()
			return res
		}
		assert.Nil(t, look("old"))
		assert.Nil(t, look("looked at"))
		time.Sleep(keptFor)
		assert.Equal(t, new("fine"), look("looked at"))
		time.Sleep(time.Second)
		assert.Nil(t, look("new"))
		assert.Equal(t, new("fine"), look("looked at"))
		assert.Nil(t, look("old"))
		assert.Equal(t, map[string]int{"old": 2, "looked at": 1, "new": 1}, calls)
	})
}

func TestWorker_EndsInTheMiddleOfACall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newWorker[string]("thing", func(ctx context.Context, _ any) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		})
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() { defer close(done); w.run(ctx) }()
		assert.Nil(t, w.want("a", func() any { return nil }))
		synctest.Wait()
		cancel()
		<-done
		assert.Nil(t, w.want("a", func() any { return nil }))
	})
}
