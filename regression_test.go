package tbot

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type sink chan int64

func (s sink) ServeUpdate(u *Update) error { s <- u.ID; return nil }
func (s sink) OnTBotError(error)           {}
func TestPollStopAnd429(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getMe") {
			w.WriteHeader(429)
			io.WriteString(w, `{"parameters":{"retry_after":29}}`)
			return
		}
		io.Copy(io.Discard, r.Body)
		close(started)
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	c, _ := NewClient().WithAccessToken("privateTOKEN").WithEndPoint(srv.URL).Build()
	defer c.Stop()
	_, err := c.GetMe()
	var api *ErrClient
	if !errors.As(err, &api) || api.RetryAfter != 29 {
		t.Fatal(err)
	}
	p, err := NewPoller().WithHandler(make(sink, 1)).WithClient(c).Start()
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("request did not start")
	}
	start := time.Now()
	p.Stop()
	p.Stop()
	if time.Since(start) > time.Second {
		t.Fatal("blocked on network")
	}
	srv.Close()
	_, err = c.GetMe()
	if err == nil || strings.Contains(err.Error(), "privateTOKEN") {
		t.Fatal("token disclosure")
	}
}

type flakyOffset struct {
	tries int
	done  chan struct{}
}

func (s *flakyOffset) GetLastUpdate() (int64, error) { return 0, nil }
func (s *flakyOffset) PutLastUpdate(id int64) error {
	s.tries++
	if s.tries == 1 {
		return errors.New("offline")
	}
	close(s.done)
	return nil
}

type scripted struct{}

func (scripted) GetUpdates(r *RequestGetUpdates) ([]*Update, error) {
	if r.Offset == 1 {
		return []*Update{{ID: 1}, {ID: 1}}, nil
	}
	return nil, io.EOF
}
func TestOffsetRetry(t *testing.T) {
	s := &flakyOffset{done: make(chan struct{})}
	out := make(sink, 3)
	p, err := NewPoller().WithFailTimeout(time.Millisecond).WithHandler(out).WithStorage(s).WithClient(scripted{}).Start()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Stop()
	select {
	case <-s.done:
	case <-time.After(time.Second):
		t.Fatal("failed to persist")
	}
	p.Stop()
	if len(out) != 1 || s.tries != 2 {
		t.Fatal(len(out), s.tries)
	}
}

type pauseEmpty struct {
	QueueStorage
	hit, release chan struct{}
	once         sync.Once
}

func (p *pauseEmpty) PeekUpdate(id int64) (*Update, error) {
	u, e := p.QueueStorage.PeekUpdate(id)
	if u == nil {
		p.once.Do(func() { close(p.hit); <-p.release })
	}
	return u, e
}
func TestQueueWake(t *testing.T) {
	s := &pauseEmpty{QueueStorage: newQueueMemoryStorage(), hit: make(chan struct{}), release: make(chan struct{})}
	out := make(sink, 2)
	q, err := NewQueue().WithStorage(s).WithHandler(out).Start()
	if err != nil {
		t.Fatal(err)
	}
	q.ServeUpdate(&Update{})
	(&Runtime{}).ServeUpdate(&Update{CallbackQuery: &CallbackQuery{From: &User{ID: 1}}})
	send := func(id int64) {
		if err := q.ServeUpdate(&Update{ID: id, Message: &Message{Chat: &Chat{ID: 1}}}); err != nil {
			t.Fatal(err)
		}
	}
	send(1)
	<-s.hit
	send(2)
	close(s.release)
	for i := int64(1); i <= 2; i++ {
		select {
		case n := <-out:
			if n != i {
				t.Fatal(n)
			}
		case <-time.After(time.Second):
			t.Fatal("lost wakeup")
		}
	}
	q.Stop()
	q.Stop()
}
func TestChatExclusion(t *testing.T) {
	vm := newValueMutex()
	var live atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer vm.Lock(7)()
			if live.Add(1) != 1 {
				t.Error("overlapping updates")
			}
			runtime.Gosched()
			live.Add(-1)
		}()
	}
	wg.Wait()
}
