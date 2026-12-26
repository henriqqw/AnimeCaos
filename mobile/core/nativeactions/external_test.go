package nativeactions

import (
	"errors"
	"testing"
	"time"
)

func TestExternalOpenerCorrelatesTrustedHostCompletion(t *testing.T) {
	var opener *ExternalOpener
	opener = NewExternalOpener(func(request ExternalOpenRequest) error {
		if request.URL != "https://anilist.co/api/v2/oauth/authorize?state=fixture" {
			t.Fatalf("URL inesperada emitida ao host: %s", request.URL)
		}
		if !opener.Complete(request.ID, "") {
			t.Fatal("host não conseguiu completar a ação correlacionada")
		}
		return nil
	}, time.Second)
	defer opener.Close()
	if err := opener.Open("https://anilist.co/api/v2/oauth/authorize?state=fixture"); err != nil {
		t.Fatalf("abertura permitida falhou: %v", err)
	}
}

func TestExternalOpenerRejectsURLsOutsideProviderOriginAllowlist(t *testing.T) {
	opener := NewExternalOpener(func(ExternalOpenRequest) error { t.Fatal("não deveria emitir URL recusada"); return nil }, time.Second)
	defer opener.Close()
	for _, raw := range []string{
		"http://anilist.co/oauth",
		"https://sub.anilist.co/oauth",
		"https://anilist.co.evil.test/oauth",
		"https://user@discord.com/oauth",
		"https://discord.com:9443/oauth",
		"https://discord.com/unrelated/path",
		"https://example.org/oauth",
		"https://github.com/henriqqw/AnimeCaosOutro",
		"https://github.com/outro/AnimeCaos",
	} {
		if err := opener.Open(raw); err == nil {
			t.Errorf("URL não permitida foi aceita: %s", raw)
		}
	}
}

func TestExternalOpenerSurfacesHostFailureAndIgnoresLateCompletion(t *testing.T) {
	requests := make(chan ExternalOpenRequest, 1)
	opener := NewExternalOpener(func(value ExternalOpenRequest) error { requests <- value; return nil }, time.Second)
	result := make(chan error, 1)
	go func() { result <- opener.Open("https://discord.com/oauth2/authorize") }()
	var request ExternalOpenRequest
	select {
	case request = <-requests:
	case <-time.After(time.Second):
		t.Fatal("host request not emitted")
	}
	if !opener.Complete(request.ID, "open_failed") {
		t.Fatal("host failure completion rejected")
	}
	if err := <-result; !errors.Is(err, ErrHostUnavailable) {
		t.Fatalf("esperava erro do host, recebeu %v", err)
	}
	if opener.Complete(request.ID, "") {
		t.Fatal("completion atrasada duplicada foi aceita")
	}
}

func TestExternalOpenerOpensTheProjectPages(t *testing.T) {
	var opener *ExternalOpener
	opener = NewExternalOpener(func(request ExternalOpenRequest) error { opener.Complete(request.ID, ""); return nil }, time.Second)
	defer opener.Close()
	for _, raw := range []string{
		"https://github.com/henriqqw/animecaos",
		"https://github.com/henriqqw/AnimeCaos/releases/download/v3.4.0/AnimeCaos-3.4.0-android.apk",
		"https://github.com/henriqqw/AnimeCaos/discussions/categories/q-a",
		"https://www.animecaos.xyz/",
		"https://www.instagram.com/getanimecaos/",
		"https://x.com/getanimecaos",
		"https://mangadex.org",
	} {
		if err := opener.Open(raw); err != nil {
			t.Errorf("%s: %v", raw, err)
		}
	}
}
