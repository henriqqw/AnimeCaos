package mobile

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"
)

const maxErrorRunes = 320

// readableError gives the text of an error for the screen. What the network
// layer of Go says ("read tcp 10.0.2.16:4312->...") means nothing to the user.
func readableError(err error) string {
	var (
		network *net.OpError
		lookup  *net.DNSError
		request *url.Error
		timeout net.Error
	)
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &timeout) && timeout.Timeout():
		return "o servidor demorou para responder; tente de novo"
	case errors.As(err, &lookup), errors.As(err, &network), errors.As(err, &request):
		return "sem conexão com o servidor; verifique a internet"
	}
	message := strings.TrimSpace(err.Error())
	if message == "" {
		return "ocorreu um erro inesperado"
	}
	if runes := []rune(message); len(runes) > maxErrorRunes {
		message = string(runes[:maxErrorRunes]) + "…"
	}
	return message
}
