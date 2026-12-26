package media

import (
	"slices"
	"strings"
	"testing"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/netx"
)

func TestOpenGivesTheSourceWhenTheGatewayIsBlocked(t *testing.T) {
	g, err := NewGateway()
	if err != nil {
		t.Fatal(err)
	}
	stream := domain.Stream{URL: "https://video.test/list.jpg", Kind: "hls", Headers: map[string]string{"Referer": "https://source.test/"}}
	source, release := g.Open(stream)
	release()
	if source.Direct || !strings.HasPrefix(source.URL, g.base) || source.MPVArgs() != nil {
		t.Fatalf("source = %+v, want the gateway", source)
	}

	g.Close()
	source, release = g.Open(stream)
	defer release()
	if !source.Direct || source.URL != stream.URL {
		t.Fatalf("source = %+v, want the address of the video", source)
	}
	if mpv := source.MPVArgs(); !slices.Contains(mpv, "--http-header-fields-append=Referer: https://source.test/") ||
		!slices.Contains(mpv, "--user-agent="+netx.UserAgent) || !slices.Contains(mpv, "--demuxer-lavf-format=hls") {
		t.Fatalf("MPV options = %q", mpv)
	}
	if ffmpeg := source.FFmpegArgs("missing"); !slices.Contains(ffmpeg, "Referer: https://source.test/\r\n") || slices.Contains(ffmpeg, "-extension_picky") {
		t.Fatalf("FFmpeg options = %q", ffmpeg)
	}
	if len(stream.Headers) != 1 {
		t.Fatalf("the headers of the stream changed: %v", stream.Headers)
	}
}
