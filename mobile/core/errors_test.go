package mobile

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"testing"
)

func TestReadableErrorHidesNetworkDetails(t *testing.T) {
	refused := &net.OpError{Op: "read", Net: "tcp", Err: errors.New("software caused connection abort")}
	for name, test := range map[string]struct {
		err  error
		want string
	}{
		"operation": {fmt.Errorf("página 3: %w", refused), "sem conexão"},
		"request":   {&url.Error{Op: "Get", URL: "https://example.test", Err: errors.New("EOF")}, "sem conexão"},
		"lookup":    {&net.DNSError{Err: "no such host", Name: "example.test"}, "sem conexão"},
		"timeout":   {fmt.Errorf("fonte: %w", context.DeadlineExceeded), "demorou"},
		"own":       {errors.New("capítulo indisponível"), "capítulo indisponível"},
		"empty":     {errors.New(" "), "erro inesperado"},
	} {
		if got := readableError(test.err); !strings.Contains(got, test.want) {
			t.Errorf("%s: %q does not contain %q", name, got, test.want)
		}
	}
	if got := readableError(errors.New(strings.Repeat("é", 400))); len([]rune(got)) != maxErrorRunes+1 {
		t.Errorf("long message has %d runes", len([]rune(got)))
	}
}
