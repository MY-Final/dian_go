package dispatch

import (
	"context"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestDispatcherPreservesConversationOrder(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	var got []int
	done := make(chan struct{})
	d := New(ctx, 4, func(item Item) {
		mu.Lock()
		got = append(got, item.Value.(int))
		if len(got) == 3 {
			close(done)
		}
		mu.Unlock()
	})
	defer d.Close()
	for i := 1; i <= 3; i++ {
		if err := d.Submit(ctx, "group:g", i); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("dispatcher did not process values")
	}
	mu.Lock()
	defer mu.Unlock()
	if !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("values = %v", got)
	}
}

func TestDispatcherAllowsDifferentConversationsToRunConcurrently(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan string, 2)
	release := make(chan struct{})
	d := New(ctx, 1, func(item Item) { started <- item.Key; <-release })
	defer d.Close()
	go d.Submit(ctx, "group:a", 1)
	go d.Submit(ctx, "group:b", 1)
	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		seen[<-started] = true
	}
	close(release)
	if len(seen) != 2 {
		t.Fatalf("started conversations = %#v", seen)
	}
}
