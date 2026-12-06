// Package credentials forwards secret operations to the Android host. The Go
// runtime never persists credential values; the host encrypts them with a key
// held by Android Keystore.
package credentials

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/henriqqw/animecaos/internal/securestore"
)

const maxCredentialBytes = 48 * 1024

var (
	ErrBrokerClosed  = errors.New("credential bridge closed")
	ErrNativeFailure = errors.New("Android credential storage failed")
)

type Request struct {
	ID        string `json:"id"`
	Operation string `json:"operation"`
	Key       string `json:"key"`
	Value     string `json:"value,omitempty"`
}

type result struct {
	value string
	code  string
}

// Broker implements securestore.Store over a private Go-to-Kotlin request
// channel. emit must enqueue the request only for the trusted native host.
type Broker struct {
	emit    func(Request) error
	timeout time.Duration
	mu      sync.Mutex
	closed  bool
	nextID  atomic.Uint64
	pending map[string]chan result
	done    chan struct{}
}

func NewBroker(emit func(Request) error, timeout time.Duration) *Broker {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Broker{emit: emit, timeout: timeout, pending: make(map[string]chan result), done: make(chan struct{})}
}

func (b *Broker) Get(key string) (string, error) {
	if err := validateKey(key); err != nil {
		return "", err
	}
	response, err := b.request("get", key, "")
	if err != nil {
		return "", err
	}
	return response.value, responseError(response.code)
}

func (b *Broker) Set(key, value string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if len(value) > maxCredentialBytes {
		return errors.New("credential value exceeds the allowed size")
	}
	response, err := b.request("set", key, value)
	if err != nil {
		return err
	}
	return responseError(response.code)
}

func (b *Broker) Delete(key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	response, err := b.request("delete", key, "")
	if err != nil {
		return err
	}
	return responseError(response.code)
}

func (b *Broker) request(operation, key, value string) (result, error) {
	if b.emit == nil {
		return result{}, ErrNativeFailure
	}
	id := fmt.Sprintf("credential-%d", b.nextID.Add(1))
	response := make(chan result, 1)
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return result{}, ErrBrokerClosed
	}
	b.pending[id] = response
	b.mu.Unlock()
	if err := b.emit(Request{ID: id, Operation: operation, Key: key, Value: value}); err != nil {
		b.remove(id)
		return result{}, ErrNativeFailure
	}
	timer := time.NewTimer(b.timeout)
	defer timer.Stop()
	select {
	case completed := <-response:
		return completed, nil
	case <-b.done:
		return result{}, ErrBrokerClosed
	case <-timer.C:
		b.mu.Lock()
		stillPending := b.pending[id] != nil
		if stillPending {
			delete(b.pending, id)
		}
		b.mu.Unlock()
		if !stillPending {
			select {
			case completed := <-response:
				return completed, nil
			default:
			}
		}
		return result{}, errors.New("Android credential operation timed out")
	}
}

// Complete associates a native result with its original request. Late,
// duplicate, and unknown completions are ignored.
func (b *Broker) Complete(id, value, code string) bool {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return false
	}
	response := b.pending[id]
	if response == nil {
		b.mu.Unlock()
		return false
	}
	response <- result{value: value, code: code}
	delete(b.pending, id)
	b.mu.Unlock()
	return true
}

func (b *Broker) Close() {
	b.mu.Lock()
	if !b.closed {
		b.closed = true
		close(b.done)
		b.pending = make(map[string]chan result)
	}
	b.mu.Unlock()
}

func (b *Broker) remove(id string) {
	b.mu.Lock()
	delete(b.pending, id)
	b.mu.Unlock()
}

func validateKey(key string) error {
	if key == "" || len(key) > 256 || strings.ContainsAny(key, "\x00\r\n") {
		return errors.New("invalid credential key")
	}
	return nil
}

func responseError(code string) error {
	switch code {
	case "":
		return nil
	case "not_found":
		return securestore.ErrNotFound
	default:
		return ErrNativeFailure
	}
}
