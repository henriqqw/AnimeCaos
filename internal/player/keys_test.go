package player

import (
	"bufio"
	"io"
	"net"
	"reflect"
	"testing"
	"time"
)

func TestBoundKeysReachTheApp(t *testing.T) {
	type message struct {
		session string
		args    []string
	}
	got := make(chan message, 4)
	c := New(func(State) {})
	c.OnMessage(func(session string, args []string) { got <- message{session, args} })
	c.state = State{Session: "a", Playing: true}
	local, remote := net.Pipe()
	done := make(chan struct{})
	go func() { c.read(local, "a", time.Now()); close(done) }()
	io.WriteString(remote, `{"event":"client-message","args":["animecaos-skip"]}`+"\n"+`{"event":"property-change","name":"time-pos","data":61.5}`+"\n")
	remote.Close()
	<-done
	select {
	case m := <-got:
		if m.session != "a" || !reflect.DeepEqual(m.args, []string{"animecaos-skip"}) {
			t.Fatalf("message %+v", m)
		}
	default:
		t.Fatal("the message of a bound key did not reach the app")
	}
	if c.State().Position != 61.5 {
		t.Fatalf("position lost after a message: %+v", c.State())
	}
}

func TestSkipCommandsGoOnlyToTheirEpisode(t *testing.T) {
	c := New(func(State) {})
	local, remote := net.Pipe()
	defer remote.Close()
	c.conn = local
	c.state = State{Session: "a", Playing: true}
	lines := make(chan string, 8)
	go func() {
		scanner := bufio.NewScanner(remote)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	if err := c.SeekTo("b", 10); err == nil {
		t.Fatal("a command for another episode reached the player")
	}
	for _, step := range []struct {
		send func() error
		want string
	}{
		{func() error { return c.BindKey("a", "TAB", "animecaos-skip") }, `{"command":["keybind","TAB","script-message animecaos-skip"]}`},
		{func() error { return c.ShowText("a", "Pular abertura (Tab)", 8*time.Second) }, `{"command":["show-text","Pular abertura (Tab)",8000]}`},
		{func() error { return c.SeekTo("a", 133.87) }, `{"command":["seek",133.87,"absolute"]}`},
	} {
		if err := step.send(); err != nil {
			t.Fatal(err)
		}
		select {
		case line := <-lines:
			if line != step.want {
				t.Fatalf("sent %s; want %s", line, step.want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("nothing sent; want %s", step.want)
		}
	}
}
