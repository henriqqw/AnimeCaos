package mobile

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/manga"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/providers"
)

func TestLiveProbe(t *testing.T) {
	if os.Getenv("ANIMECAOS_LIVE_PROBE") == "" {
		t.Skip("teste de rede real: defina ANIMECAOS_LIVE_PROBE=1 para executar")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	client := netx.New()
	ps := []domain.AnimeProvider{
		providers.NewAnimeFire(client),
		providers.NewSushiAnimes(client),
		providers.NewOnlineCC(client),
		providers.NewOtakulogia(client),
		providers.NewAnimesFHD(client),
	}
	for _, p := range ps {
		func() {
			defer func() { recover() }()
			t.Logf("=== provider %s", p.Name())
			res, err := p.Search(ctx, "one piece", 1)
			if err != nil {
				t.Logf("search err: %v", err)
				return
			}
			t.Logf("search items: %d", len(res.Items))
			if len(res.Items) == 0 {
				return
			}
			for i := 0; i < len(res.Items) && i < 2; i++ {
				it := res.Items[i]
				t.Logf("item[%d]: %s id=%s title=%q audio=%q", i, it.Provider, it.ID, it.Title, it.Audio)
				d, err := p.Details(ctx, it)
				if err != nil {
					t.Logf("  details err: %v", err)
					continue
				}
				t.Logf("  details: %d eps; first=%+v", len(d.Episodes), firstEp(d.Episodes))
				for j := 0; j < len(d.Episodes) && j < 2; j++ {
					ep := d.Episodes[j]
					streams, err := p.Resolve(ctx, ep)
					if err != nil {
						t.Logf("  resolve ep%d err: %v", j, err)
						continue
					}
					for k, s := range streams {
						if k > 2 {
							break
						}
						probe(t, ctx, s, fmt.Sprintf("ep%d stream%d", j, k))
					}
				}
			}
		}()
	}
	ms := manga.New(client)
	md, err := ms.Discover(ctx)
	if err == nil {
		t.Logf("manga discover popular=%d updated=%d publishing=%d cats=%d", len(md.Popular), len(md.RecentlyUpdated), len(md.Publishing), len(md.Categories))
		if len(md.Popular) > 0 {
			chs, e := ms.Chapters(ctx, md.Popular[0].ID)
			t.Logf("manga %q chapters=%d err=%v", md.Popular[0].Title, len(chs), e)
			if len(chs) > 0 {
				pages, e := ms.Pages(ctx, chs[0].ID)
				t.Logf("manga pages=%d err=%v first=%v", len(pages), e, firstN(pages, 1))
				if len(pages) > 0 {
					req, _ := http.NewRequestWithContext(ctx, "GET", pages[0], nil)
					req.Header.Set("User-Agent", "AnimeCaos (+https://github.com/henriqqw/AnimeCaos)")
					r, e := http.DefaultClient.Do(req)
					if e == nil {
						b, _ := io.ReadAll(r.Body)
						r.Body.Close()
						t.Logf("manga page status=%d ct=%s bytes=%d", r.StatusCode, r.Header.Get("Content-Type"), len(b))
					} else {
						t.Logf("manga page err=%v", e)
					}
				}
			}
		}
	} else {
		t.Logf("manga discover err: %v", err)
	}
}

func firstEp(e []domain.Episode) domain.Episode {
	if len(e) > 0 {
		return e[0]
	}
	return domain.Episode{}
}
func firstN(s []string, n int) []string {
	if len(s) < n {
		return s
	}
	return s[:n]
}

func probe(t *testing.T, ctx context.Context, s domain.Stream, label string) {
	req, err := http.NewRequestWithContext(ctx, "GET", s.URL, nil)
	if err != nil {
		t.Logf("  %s bad url: %v", label, err)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 AnimeCaos/3.0")
	for k, v := range s.Headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Range", "bytes=0-1023")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Logf("  %s kind=%s audio=%q url=%s GET err=%v", label, s.Kind, s.Audio, trimURL(s.URL), err)
		return
	}
	b, _ := io.ReadAll(io.LimitReader(r.Body, 64))
	r.Body.Close()
	t.Logf("  %s kind=%s audio=%q hdr=%v url=%s -> status=%d ct=%s len=%d prefix=%q", label, s.Kind, s.Audio, s.Headers, trimURL(s.URL), r.StatusCode, r.Header.Get("Content-Type"), len(b), string(b[:min(32, len(b))]))
}

func trimURL(u string) string {
	if len(u) > 110 {
		return u[:110] + "..."
	}
	return u
}
