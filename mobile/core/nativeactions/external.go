// Package nativeactions brokers narrowly scoped actions from shared Go
// services to the trusted Android host.
package nativeactions

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var ErrHostUnavailable = errors.New("Android host cannot open the OAuth browser")

type ExternalOpenRequest struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type result struct{ code string }

// ExternalOpener accepts only HTTPS authorization URLs for providers whose
// redirect and OAuth semantics are implemented by the shared account service.
type ExternalOpener struct {
	emit    func(ExternalOpenRequest) error
	timeout time.Duration
	nextID  atomic.Uint64
	mu      sync.Mutex
	closed  bool
	pending map[string]chan result
	done    chan struct{}
}

func NewExternalOpener(emit func(ExternalOpenRequest) error, timeout time.Duration) *ExternalOpener {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &ExternalOpener{emit: emit, timeout: timeout, pending: make(map[string]chan result), done: make(chan struct{})}
}

func (o *ExternalOpener) Open(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Fragment != "" || (parsed.Port() != "" && parsed.Port() != "443") || !allowedOAuthURL(parsed) {
		return errors.New("URL OAuth externa não permitida")
	}
	if o.emit == nil {
		return ErrHostUnavailable
	}
	id := fmt.Sprintf("external-open-%d", o.nextID.Add(1))
	response := make(chan result, 1)
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return errors.New("Android external action broker closed")
	}
	o.pending[id] = response
	o.mu.Unlock()
	if err := o.emit(ExternalOpenRequest{ID: id, URL: parsed.String()}); err != nil {
		o.remove(id)
		return ErrHostUnavailable
	}
	timer := time.NewTimer(o.timeout)
	defer timer.Stop()
	select {
	case completed := <-response:
		if completed.code != "" {
			return ErrHostUnavailable
		}
		return nil
	case <-o.done:
		return errors.New("Android external action broker closed")
	case <-timer.C:
		o.remove(id)
		return errors.New("Android browser handoff timed out")
	}
}

func (o *ExternalOpener) Complete(id, code string) bool {
	if len(id) > 128 || len(code) > 32 || (code != "" && code != "open_failed") {
		return false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closed {
		return false
	}
	response := o.pending[id]
	if response == nil {
		return false
	}
	response <- result{code: code}
	delete(o.pending, id)
	return true
}

func (o *ExternalOpener) Close() {
	o.mu.Lock()
	if !o.closed {
		o.closed = true
		close(o.done)
		o.pending = make(map[string]chan result)
	}
	o.mu.Unlock()
}

func (o *ExternalOpener) remove(id string) {
	o.mu.Lock()
	delete(o.pending, id)
	o.mu.Unlock()
}

func allowedOAuthURL(parsed *url.URL) bool {
	switch strings.ToLower(parsed.Hostname()) {
	case "anilist.co":
		return parsed.Path == "/api/v2/oauth/authorize"
	case "myanimelist.net":
		return parsed.Path == "/v1/oauth2/authorize"
	case "discord.com":
		return parsed.Path == "/oauth2/authorize"
	default:
		return false
	}
}
