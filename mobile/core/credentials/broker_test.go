package credentials

import (
	"errors"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/securestore"
)

func TestBrokerGetSetDeleteWaitForCorrelatedNativeCompletion(t *testing.T) {
	requests := make(chan Request, 3)
	broker := NewBroker(func(request Request) error { requests <- request; return nil }, time.Second)
	t.Cleanup(broker.Close)

	setResult := make(chan error, 1)
	go func() { setResult <- broker.Set("anilist", "token-value") }()
	set := receiveRequest(t, requests)
	if set.Operation != "set" || set.Key != "anilist" || set.Value != "token-value" {
		t.Fatalf("unexpected set request: %+v", set)
	}
	if broker.Complete(set.ID+"-wrong", "", "") {
		t.Fatal("completion with a different request ID must be ignored")
	}
	if !broker.Complete(set.ID, "", "") {
		t.Fatal("matching native set completion was rejected")
	}
	if err := <-setResult; err != nil {
		t.Fatalf("set should complete successfully: %v", err)
	}

	getResult := make(chan struct {
		value string
		err   error
	}, 1)
	go func() {
		value, err := broker.Get("anilist")
		getResult <- struct {
			value string
			err   error
		}{value, err}
	}()
	get := receiveRequest(t, requests)
	if get.Operation != "get" || get.Key != "anilist" || get.Value != "" {
		t.Fatalf("unexpected get request: %+v", get)
	}
	broker.Complete(get.ID, "token-value", "")
	if result := <-getResult; result.err != nil || result.value != "token-value" {
		t.Fatalf("get completion mismatch: %+v", result)
	}

	deleteResult := make(chan error, 1)
	go func() { deleteResult <- broker.Delete("anilist") }()
	remove := receiveRequest(t, requests)
	if remove.Operation != "delete" || remove.Key != "anilist" {
		t.Fatalf("unexpected delete request: %+v", remove)
	}
	broker.Complete(remove.ID, "", "not_found")
	if err := <-deleteResult; !securestore.IsNotFound(err) {
		t.Fatalf("delete not-found should map to securestore.ErrNotFound, got %v", err)
	}
}

func TestBrokerRejectsInvalidAndOversizedValues(t *testing.T) {
	broker := NewBroker(func(Request) error { t.Fatal("invalid input reached native host"); return nil }, time.Second)
	t.Cleanup(broker.Close)
	if _, err := broker.Get(""); err == nil {
		t.Fatal("empty key must be rejected")
	}
	if err := broker.Set("key", string(make([]byte, maxCredentialBytes+1))); err == nil {
		t.Fatal("oversized value must be rejected")
	}
}

func TestBrokerTimeoutAndCloseReleaseWaitingCalls(t *testing.T) {
	requests := make(chan Request, 2)
	broker := NewBroker(func(request Request) error { requests <- request; return nil }, 25*time.Millisecond)
	if _, err := broker.Get("key"); err == nil {
		t.Fatal("uncompleted native operation must time out")
	}
	timedOut := <-requests
	if broker.Complete(timedOut.ID, "late", "") {
		t.Fatal("completion after timeout must be ignored")
	}

	result := make(chan error, 1)
	go func() { _, err := broker.Get("key"); result <- err }()
	pending := <-requests
	broker.Close()
	if broker.Complete(pending.ID, "late", "") {
		t.Fatal("completion after broker close must be ignored")
	}
	if err := <-result; !errors.Is(err, ErrBrokerClosed) {
		t.Fatalf("closing broker must unblock pending call, got %v", err)
	}
}

func receiveRequest(t *testing.T, requests <-chan Request) Request {
	t.Helper()
	select {
	case request := <-requests:
		return request
	case <-time.After(time.Second):
		t.Fatal("native credential request was not emitted")
		return Request{}
	}
}
