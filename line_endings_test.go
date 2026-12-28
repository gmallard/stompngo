package stompngo

import (
	"bufio"
	"strings"
	"testing"
)

func TestConnectResponseLineEndings(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n"} {
		wire := strings.Join([]string{"CONNECTED", "version:1.2", "session:test", "", "\x00"}, eol)
		f, err := connectResponse(wire)
		if err != nil {
			t.Fatalf("EOL %q: %v", eol, err)
		}
		if f.Command != CONNECTED || f.Headers.Value(HK_VERSION) != SPL_12 || f.Headers.Value(HK_SESSION) != "test" {
			t.Errorf("EOL %q: unexpected response %#v", eol, f)
		}
	}
	const body = "first\r\n\r\nsecond"
	f, err := connectResponse("ERROR\nmessage:test\r\n\r\n" + body + "\x00")
	if err != nil || string(f.Body) != body {
		t.Errorf("unexpected ERROR response: %#v, %v", f, err)
	}
}

func TestReadFrameLineEndings(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n"} {
		const body = "a\r\nb"
		wire := strings.Join([]string{"", "MESSAGE", "destination:/test ", "content-length:4", "", body + "\x00"}, eol)
		c := &Connection{
			protocol: SPL_12,
			rdr:      bufio.NewReader(strings.NewReader(wire)),
			dld:      new(deadlineData),
		}
		if f, err := c.readFrame(); err != nil || f.Command != "" {
			t.Fatalf("EOL %q: unexpected heartbeat %#v, %v", eol, f, err)
		}
		f, err := c.readFrame()
		if err != nil {
			t.Fatalf("EOL %q: %v", eol, err)
		}
		if f.Command != MESSAGE || f.Headers.Value("destination") != "/test " || string(f.Body) != body {
			t.Errorf("EOL %q: unexpected frame %#v", eol, f)
		}
	}
}

func TestConnectResponseWithoutHeaders(t *testing.T) {
	const body = "first\n\nsecond"
	f, err := connectResponse("ERROR\r\n\r\n" + body + "\x00")
	if err != nil || len(f.Headers) != 0 || string(f.Body) != body {
		t.Errorf("unexpected headerless ERROR response: %#v, %v", f, err)
	}
}
