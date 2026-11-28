package xhttp

import (
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type closeCounter struct { count atomic.Int32 }
func (c *closeCounter) Read([]byte)(int,error){return 0,io.EOF}
func (c *closeCounter) Write(p []byte)(int,error){return len(p),nil}
func (c *closeCounter) Close()error{c.count.Add(1);return nil}

func TestXHTTPConnConcurrentCloseAndDeadlines(t *testing.T){
	reader,writer:=&closeCounter{},&closeCounter{}
	var released atomic.Int32
	c:=&Conn{reader:reader,writer:writer,onClose:func(){released.Add(1)}}
	var wg sync.WaitGroup
	for i:=0;i<32;i++{
		wg.Add(2)
		go func(){defer wg.Done();_ = c.SetDeadline(time.Now().Add(time.Hour));_ = c.SetDeadline(time.Time{})}()
		go func(){defer wg.Done();_ = c.Close()}()
	}
	wg.Wait()
	if reader.count.Load()!=1 || writer.count.Load()!=1 || released.Load()!=1 {t.Fatal("stream resources released more than once")}
	if err:=c.SetDeadline(time.Now().Add(time.Hour));!errors.Is(err,net.ErrClosed){t.Fatal("closed stream accepted deadline")}
}

func TestXHTTPConnDeadlineExpiryClosesOnce(t *testing.T){
	done:=make(chan struct{})
	c:=&Conn{reader:&closeCounter{},writer:&closeCounter{},onClose:func(){close(done)}}
	if err:=c.SetDeadline(time.Now());err!=nil{t.Fatal(err)}
	select{case <-done:case <-time.After(3*time.Second):t.Fatal("deadline did not close stream")}
	if err:=c.Close();err!=nil{t.Fatal(err)}
}
