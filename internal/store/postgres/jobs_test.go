package postgres

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestListenReturnsWhenContextAlreadyDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got := make(chan error, 1)
	go func() { got <- listen(ctx, nil, nil) }()
	select {
	case err := <-got:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("listen = %v, want %v", err, context.Canceled)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("listen did not return")
	}
}
