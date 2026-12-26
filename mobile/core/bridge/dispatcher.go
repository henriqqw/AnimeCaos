package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

const ContractVersion = 1

type BridgeError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
}

type Response struct {
	Version int             `json:"version"`
	ID      string          `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *BridgeError    `json:"error,omitempty"`
}

type Handler func(context.Context, json.RawMessage) (any, *BridgeError)

type Dispatcher struct {
	maxBytes int
	mu       sync.RWMutex
	handlers map[string]Handler
}

var methodPattern = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*(\.[a-z][a-zA-Z0-9]*)+$`)

func NewDispatcher(maxBytes int) *Dispatcher {
	if maxBytes <= 0 {
		maxBytes = 64 * 1024
	}
	return &Dispatcher{maxBytes: maxBytes, handlers: make(map[string]Handler)}
}

func (d *Dispatcher) Register(method string, handler Handler) error {
	if !methodPattern.MatchString(method) || handler == nil {
		return errors.New("método e handler válidos são obrigatórios")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, exists := d.handlers[method]; exists {
		return fmt.Errorf("método já registrado: %s", method)
	}
	d.handlers[method] = handler
	return nil
}

func (d *Dispatcher) Dispatch(ctx context.Context, raw []byte) []byte {
	request := Request{}
	if len(raw) > d.maxBytes {
		return encode(Response{Version: ContractVersion, Error: bridgeError("payload_too_large", "requisição excede o limite permitido")})
	}
	if err := json.Unmarshal(raw, &request); err != nil {
		return encode(Response{Version: ContractVersion, Error: bridgeError("invalid_request", "envelope JSON inválido")})
	}
	response := Response{Version: ContractVersion, ID: request.ID}
	if err := request.validate(); err != nil {
		response.Error = bridgeError("invalid_request", err.Error())
		return encode(response)
	}
	if request.Version != ContractVersion {
		response.Error = bridgeError("unsupported_version", "versão de contrato não suportada")
		return encode(response)
	}
	d.mu.RLock()
	handler := d.handlers[request.Method]
	d.mu.RUnlock()
	if handler == nil {
		response.Error = bridgeError("method_not_allowed", "método não permitido")
		return encode(response)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	// An operation cancelled while it waited for a thread does not start.
	if ctx.Err() != nil {
		response.Error = bridgeError("cancelled", "operação cancelada")
		return encode(response)
	}
	result, handlerErr := handler(ctx, request.Args)
	if handlerErr != nil {
		response.Error = handlerErr
		if response.Error.Code == "" {
			response.Error.Code = "operation_failed"
		}
		return encode(response)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		response.Error = bridgeError("invalid_result", "resultado não pode ser serializado")
		return encode(response)
	}
	response.Result = encoded
	return encode(response)
}

type Request struct {
	Version int             `json:"version"`
	ID      string          `json:"id"`
	Method  string          `json:"method"`
	Args    json.RawMessage `json:"args"`
}

func (r Request) validate() error {
	if r.Version <= 0 || len(r.ID) == 0 || len(r.ID) > 128 || strings.ContainsAny(r.ID, "\r\n\x00") || !methodPattern.MatchString(r.Method) || len(r.Args) == 0 || !json.Valid(r.Args) || string(r.Args) == "null" {
		return errors.New("campos obrigatórios ou formato inválido")
	}
	return nil
}

func bridgeError(code, message string) *BridgeError {
	return &BridgeError{Code: code, Message: message}
}

func ErrorResponse(id, code, message string) []byte {
	return encode(Response{Version: ContractVersion, ID: id, Error: bridgeError(code, message)})
}

func encode(response Response) []byte {
	encoded, err := json.Marshal(response)
	if err != nil {
		return []byte(`{"version":1,"error":{"code":"encoding_error","message":"falha ao codificar resposta"}}`)
	}
	return encoded
}
