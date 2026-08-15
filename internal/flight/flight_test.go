package flight

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestDedupeSameKey(t *testing.T) {
	g := New()
	var calls int32
	started := make(chan struct{})
	release := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := g.Do("k", func() (interface{}, error) {
				atomic.AddInt32(&calls, 1)
				close(started)
				<-release
				return "v", nil
			})
			if err != nil {
				t.Errorf("%v", err)
			}
		}()
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("fn not started")
	}
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if calls != 1 {
		t.Fatalf("want 1 call, got %d", calls)
	}
	_, _ = g.Do("k", func() (interface{}, error) {
		atomic.AddInt32(&calls, 1)
		return "v2", nil
	})
	if calls != 2 {
		t.Fatalf("want second wave call, got %d", calls)
	}
}
