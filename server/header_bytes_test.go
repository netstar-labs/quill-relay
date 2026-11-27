package server

import (
	"net/http"
	"strings"
	"testing"
)

// The relay bounds the size of a request's headers (serve.go, MaxHeaderBytes), and
// the bound is not Go's default of 1 MiB: a header far over it is refused 431 and
// the connection is closed, and a header well under it is served. The sizes are not
// the bound itself. net/http allows its configured bound and 4 KiB more on HTTP/1.1,
// so a test of a size near the bound would pin the library's arithmetic; these two
// are 8 KiB, well under, and 40 KiB, well over, and a bound raised to the default
// (1 MiB) or removed lets the second one in.
func TestARequestWithAHugeHeaderIsRefusedAndOneWithAnOrdinaryHeaderIsServed(t *testing.T) {
	k := startKeyed(t, `{"alice":`+everything+`}`, nil)
	path, _ := k.client("alice")
	c := k.http(certOf(t, path), false)
	call := func(pad int) (*http.Response, error) {
		req, err := http.NewRequest("GET", "https://"+k.addr+base+"/head", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Pad", strings.Repeat("a", pad))
		return c.Do(req)
	}

	resp, err := call(8 << 10)
	if err != nil {
		t.Fatalf("a request with an 8 KiB header: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("a request with an 8 KiB header: %d, want 200", resp.StatusCode)
	}

	resp, err = call(40 << 10)
	if err != nil {
		t.Fatalf("a request with a 40 KiB header: %v, want the 431 answer", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusRequestHeaderFieldsTooLarge || !resp.Close {
		t.Fatalf("a request with a 40 KiB header: %d, connection closing: %v, want 431 and a closing connection", resp.StatusCode, resp.Close)
	}
}
