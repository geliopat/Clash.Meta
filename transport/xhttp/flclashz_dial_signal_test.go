package xhttp

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/metacubex/http"
)

type delayedDialTransport struct {
	entered chan struct{}
	release chan struct{}
	body *trackedDialBody
}
func (d *delayedDialTransport) RoundTrip(*http.Request)(*http.Response,error) {
	close(d.entered)
	<-d.release
	return &http.Response{StatusCode:200,Status:"200 OK",Body:d.body},nil
}
type trackedDialBody struct {
	io.Reader
	closed chan struct{}
	once sync.Once
}
func (b *trackedDialBody) Close()error { b.once.Do(func(){close(b.closed)});return nil }

func TestXHTTPDialCancellationAndLateResponse(t *testing.T) {
	for _,mode:=range []string{"stream-one","stream-up","packet-up"} {
		t.Run(mode,func(t *testing.T){
			body:=&trackedDialBody{Reader:strings.NewReader("late"),closed:make(chan struct{})}
			rt:=&delayedDialTransport{entered:make(chan struct{}),release:make(chan struct{}),body:body}
			var release sync.Once
			defer release.Do(func(){close(rt.release)})
			client,err:=NewClient(&Config{Host:"example.com",Path:"/xhttp",Mode:mode},func()http.RoundTripper{return rt},nil,false)
			if err!=nil {t.Fatal(err)}
			defer client.Close()
			ctx,cancel:=context.WithCancel(context.Background())
			defer cancel()
			done:=make(chan error,1)
			go func(){conn,err:=client.Dial(ctx);if conn!=nil {_=conn.Close()};done<-err}()
			select {case <-rt.entered:case <-time.After(3*time.Second):t.Fatal("transport not started")}
			cancel()
			select {
			case err:=<-done:if !errors.Is(err,context.Canceled){t.Fatalf("unexpected cancellation error: %v",err)}
			case <-time.After(3*time.Second):t.Fatal("dial waited for delayed transport")
			}
			release.Do(func(){close(rt.release)})
			select {case <-body.closed:case <-time.After(3*time.Second):t.Fatal("late response body leaked")}
		})
	}
}

func TestXHTTPDialSignalLateGotConnAndTerminalError(t *testing.T) {
	s:=newDialSignal()
	expected:=errors.New("terminal failure")
	s.finish(expected)
	if err:=s.wait(context.Background());!errors.Is(err,expected){t.Fatal(err)}
	var wg sync.WaitGroup
	for i:=0;i<16;i++ {wg.Add(1);go func(){defer wg.Done();s.connected()}()}
	wg.Wait()
	s=newDialSignal()
	s.connected()
	if err:=s.wait(context.Background());err!=nil{t.Fatal(err)}
}
