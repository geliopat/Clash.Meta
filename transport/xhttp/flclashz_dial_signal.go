package xhttp

import (
	"context"
	"sync"
)

// dialSignal separates connection readiness from terminal RoundTrip result.
// GotConn may run more than once or late; never send on a closed channel.
// Cancellation must unblock a caller even when the transport delays returning.
type dialSignal struct {
	ready chan struct{}
	result chan error
	once sync.Once
}

func newDialSignal() *dialSignal {
	return &dialSignal{ready:make(chan struct{}),result:make(chan error,1)}
}

func (s *dialSignal) connected() {
	s.once.Do(func(){close(s.ready)})
}

func (s *dialSignal) finish(err error) {
	s.result<-err
}

func (s *dialSignal) wait(ctx context.Context) error {
	if err:=ctx.Err();err!=nil{return err}
	select {
	case <-ctx.Done():return ctx.Err()
	case <-s.ready:return ctx.Err()
	case err:=<-s.result:
		if ctx.Err()!=nil{return ctx.Err()}
		// Preserve asynchronous stream behavior when a real connection
		// already exists, even if headers report an error immediately.
		select {case <-s.ready:return nil;default:return err}
	}
}
