package bridge

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestDispatchReturnsCorrelatedHandlerResult(t *testing.T) {
	d := NewDispatcher(256)
	if err := d.Register("system.health", func(context.Context, json.RawMessage) (any, *BridgeError) {
		return map[string]any{"ready": true}, nil
	}); err != nil {
		t.Fatal(err)
	}

	got := d.Dispatch(context.Background(), []byte(`{"version":1,"id":"op-1","method":"system.health","args":{}}`))
	var response Response
	if err := json.Unmarshal(got, &response); err != nil {
		t.Fatalf("resposta inválida: %v", err)
	}
	if response.ID != "op-1" || response.Version != ContractVersion || response.Error != nil {
		t.Fatalf("correlação/erro inesperados: %+v", response)
	}
	var result map[string]bool
	if err := json.Unmarshal(response.Result, &result); err != nil || !result["ready"] {
		t.Fatalf("resultado inesperado: %s (%v)", response.Result, err)
	}
}

func TestDispatchRejectsUnregisteredMethod(t *testing.T) {
	d := NewDispatcher(256)
	got := d.Dispatch(context.Background(), []byte(`{"version":1,"id":"op-2","method":"filesystem.read","args":{}}`))
	var response Response
	if err := json.Unmarshal(got, &response); err != nil {
		t.Fatal(err)
	}
	if response.Error == nil || response.Error.Code != "method_not_allowed" {
		t.Fatalf("método sem allowlist não foi recusado: %+v", response)
	}
}

func TestDispatchRejectsUnsupportedVersionAndOversizedPayload(t *testing.T) {
	d := NewDispatcher(80)
	for _, request := range []string{
		`{"version":2,"id":"v","method":"system.health","args":{}}`,
		`{"version":1,"id":"oversized","method":"system.health","args":{"padding":"` + strings.Repeat("x", 100) + `"}}`,
	} {
		response := decodeResponse(t, d.Dispatch(context.Background(), []byte(request)))
		if response.Error == nil {
			t.Fatalf("request deveria ser recusado: %+v", response)
		}
	}
}

func TestDispatchRejectsMalformedEnvelope(t *testing.T) {
	d := NewDispatcher(256)
	response := decodeResponse(t, d.Dispatch(context.Background(), []byte(`{"version":1,"id":"","method":"system.health","args":{}}`)))
	if response.Error == nil || response.Error.Code != "invalid_request" {
		t.Fatalf("envelope inválido não foi recusado: %+v", response)
	}
}

func decodeResponse(t *testing.T, raw []byte) Response {
	t.Helper()
	var response Response
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}
	return response
}
