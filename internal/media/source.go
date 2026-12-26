package media

import (
	"bytes"
	"maps"
	"net"
	"os/exec"
	"strings"
	"time"

	"github.com/henriqqw/animecaos/internal/domain"
	"github.com/henriqqw/animecaos/internal/netx"
	"github.com/henriqqw/animecaos/internal/platform"
)

// Source is where MPV and FFmpeg read a video from: a file, the gateway or,
// with Direct, the server of the video itself.
type Source struct {
	URL string
	// Direct sources need Headers and, with HLS, options that accept segments
	// with any extension: without the gateway nothing else provides them.
	Direct  bool
	HLS     bool
	Headers map[string]string
}

// localTimeout is long for a connection inside the computer, which takes less
// than a millisecond unless something discards it.
const localTimeout = 2 * time.Second

// Reachable reports whether this computer lets the app connect to the gateway.
// Security software and VPNs can block it, and then nothing plays.
func (g *Gateway) Reachable() bool {
	conn, err := net.DialTimeout("tcp", strings.TrimPrefix(g.base, "http://"), localTimeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// Open is Register for a program that reads the video: it gives the source
// itself when the gateway cannot be reached.
func (g *Gateway) Open(s domain.Stream) (Source, func()) {
	if g.Reachable() {
		u, release := g.Register(s)
		return Source{URL: u}, release
	}
	headers := maps.Clone(s.Headers)
	if headers == nil {
		headers = map[string]string{}
	}
	if headers["User-Agent"] == "" {
		headers["User-Agent"] = netx.UserAgent
	}
	return Source{URL: s.URL, Direct: true, HLS: s.Kind == "hls", Headers: headers}, func() {}
}

// FFmpegArgs are the input options that program, FFmpeg or FFprobe, needs before
// the address.
func (s Source) FFmpegArgs(program string) []string {
	args := []string{"-allowed_extensions", "ALL"}
	if !s.Direct {
		return args
	}
	var headers strings.Builder
	for name, value := range s.Headers {
		if name != "User-Agent" {
			headers.WriteString(name + ": " + value + "\r\n")
		}
	}
	args = append(args, "-user_agent", s.Headers["User-Agent"], "-headers", headers.String())
	if s.HLS {
		// multiple_requests avoids the I/O error FFmpeg reports at the end of
		// a download whose playlist came in chunks; see Gateway.serve.
		args = append(args, "-multiple_requests", "1", "-f", "hls")
		if checksSegmentNames(program) {
			args = append(args, "-allowed_segment_extensions", "ALL", "-extension_picky", "0")
		}
	}
	return args
}

// checksSegmentNames reports whether program refuses segments by extension.
// FFmpeg 6.1, in the Linux package, does not, and an option it does not know is
// an error. MPV only logs one.
func checksSegmentNames(program string) bool {
	command := exec.Command(program, "-hide_banner", "-h", "demuxer=hls")
	platform.HideConsole(command)
	help, _ := command.Output()
	return bytes.Contains(help, []byte("-extension_picky"))
}

// MPVArgs are the options MPV needs besides the usual ones.
func (s Source) MPVArgs() []string {
	if !s.Direct {
		return nil
	}
	args := []string{"--user-agent=" + s.Headers["User-Agent"]}
	for name, value := range s.Headers {
		if name != "User-Agent" {
			args = append(args, "--http-header-fields-append="+name+": "+value)
		}
	}
	if s.HLS {
		args = append(args, "--demuxer=lavf", "--demuxer-lavf-format=hls",
			"--demuxer-lavf-o=allowed_extensions=ALL,allowed_segment_extensions=ALL,extension_picky=0")
	}
	return args
}
