package xhttp

import (
	"errors"
	"io"
	"net"
	"sync"
	"time"

	"github.com/metacubex/mihomo/common/httputils"
)

type Conn struct {
	writer  io.WriteCloser
	reader  io.ReadCloser
	onClose func()
	httputils.NetAddr

	// deadlines
	deadlineMu sync.Mutex
	deadline *time.Timer
	deadlineEpoch uint64
	closed bool
	closeOnce sync.Once
	closeErr error
}

func (c *Conn) Write(b []byte) (int, error) {
	return c.writer.Write(b)
}

func (c *Conn) Read(b []byte) (int, error) {
	return c.reader.Read(b)
}

func (c *Conn) Close() error {
	c.closeOnce.Do(func() {
		c.deadlineMu.Lock()
		c.closed = true
		c.deadlineEpoch++
		if c.deadline != nil {
			c.deadline.Stop()
			c.deadline = nil
		}
		c.deadlineMu.Unlock()
		err := c.writer.Close()
		err2 := c.reader.Close()
		if c.onClose != nil {
			c.onClose()
		}
		c.closeErr = errors.Join(err, err2)
	})
	return c.closeErr
}

func (c *Conn) SetReadDeadline(t time.Time) error  { return c.SetDeadline(t) }
func (c *Conn) SetWriteDeadline(t time.Time) error { return c.SetDeadline(t) }

func (c *Conn) SetDeadline(t time.Time) error {
	c.deadlineMu.Lock()
	defer c.deadlineMu.Unlock()
	if c.closed { return net.ErrClosed }
	c.deadlineEpoch++
	epoch := c.deadlineEpoch
	if c.deadline != nil {
		c.deadline.Stop()
		c.deadline = nil
	}
	if t.IsZero() { return nil }
	c.deadline = time.AfterFunc(time.Until(t),func() {
		c.deadlineMu.Lock()
		if c.closed || c.deadlineEpoch != epoch {
			c.deadlineMu.Unlock()
			return
		}
		// Once a deadline actually expires, it has won over future resets.
		c.closed = true
		c.deadlineMu.Unlock()
		_ = c.Close()
	})
	return nil
}
