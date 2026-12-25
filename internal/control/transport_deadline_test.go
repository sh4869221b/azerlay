package control

import (
	"context"
	"net"
	"os"
	"testing"
)

// Model a context whose deadline expires between two successive Err calls.
type deadlineTransitionContext struct {
	context.Context
	calls int
}

func (c *deadlineTransitionContext) Err() error {
	c.calls++
	if c.calls == 1 {
		return nil
	}
	return context.DeadlineExceeded
}

func TestTransportErrorDeadlineTransition(t *testing.T) {
	ctx := &deadlineTransitionContext{Context: context.Background()}
	err := &net.OpError{Op: "read", Net: "unix", Err: os.ErrDeadlineExceeded}
	if got := transportError(ctx, err).Code; got != ERR_CONTROL_TIMEOUT {
		t.Fatalf("error = %s; want %s", got, ERR_CONTROL_TIMEOUT)
	}
}
