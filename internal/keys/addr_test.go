package keys

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"testing"
)

// addrIsOneHost is what the client does with an address before it dials it
// (Enrol builds "https://"+addr): the whole of addr must be the URL's host.
func addrIsOneHost(addr string) error {
	u, err := url.Parse("https://" + addr)
	if err != nil {
		return err
	}
	if u.Host != addr || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("the URL is not the host alone: " + u.String())
	}
	return nil
}

// L2F-1: a bracket holds an IPv6 address and nothing else. ValidAddr took the
// host out of the brackets and judged it as an IP address or a name, so
// "[0]:1", "[1.2.3.4]:80" and "[relay.example]:443" passed, and issue,
// keygen -relay and ParseToken accepted an address that url.Parse refuses and
// that no client can dial.
func TestBracketsHoldAnIPv6AddressAndNothingElse(t *testing.T) {
	for _, addr := range []string{
		"[::1]:80", "[::]:1", "[2001:db8::1]:443", "[2001:DB8::1]:443", "[::ffff:1.2.3.4]:80",
		"127.0.0.1:80", "0.0.0.0:1", "relay.example:443", "localhost:8443", "0:1",
	} {
		if !ValidAddr(addr) {
			t.Errorf("ValidAddr(%q) = false", addr)
		}
		if err := addrIsOneHost(addr); err != nil {
			t.Errorf("%q is valid and not a URL host: %v", addr, err)
		}
	}
	for _, addr := range []string{
		"[0]:1", "[1.2.3.4]:80", "[127.0.0.1]:80", "[relay.example]:443", "[localhost]:8443", "[a]:1", "[-]:1", "[1]:1",
		"[::1%eth0]:80", "[fe80::1%25eth0]:80", "[]:80", "[::1]", "[[::1]]:80", "[::1]x:80", "[::1]:0", "[::1]:07",
		"::1:80", "::1", "[::1:80",
	} {
		if ValidAddr(addr) {
			t.Errorf("ValidAddr(%q) = true", addr)
		}
	}
}

// The same addresses through the token: a token that names an address the
// client cannot dial is not an enrolment token.
func TestATokenWithABracketedNonIPv6HostIsRefused(t *testing.T) {
	var pin ID
	pin[0] = 9
	var secret Secret
	secret[0] = 1
	for addr, ok := range map[string]bool{
		"[::1]:80": true, "127.0.0.1:80": true, "relay.example:443": true,
		"[0]:1": false, "[1.2.3.4]:80": false, "[relay.example]:443": false,
	} {
		_, err := ParseToken(Token{Addr: addr, Pin: pin, Secret: secret}.String())
		if ok != (err == nil) || (!ok && !errors.Is(err, ErrToken)) {
			t.Errorf("ParseToken of a token for %q: %v, want accepted = %v", addr, err, ok)
		}
	}
}

// L2F-1: whatever ValidAddr accepts is, in url.Parse's eyes, nothing but a
// host and a port.
func FuzzValidAddr(f *testing.F) {
	for _, s := range []string{
		"relay.example:7443", "127.0.0.1:80", "[::1]:80", "[2001:db8::1]:443", "[::ffff:1.2.3.4]:80",
		"[0]:1", "[1.2.3.4]:80", "[relay.example]:443", "[::1%eth0]:1", "[fe80::1%25eth0]:1",
		"a@b:1", "a/b:1", "a:1?b", "a#b:1", "[::1]", ":1", "", "[]:1", "a:65536", "a:0", "a:01",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, addr string) {
		if !ValidAddr(addr) {
			return
		}
		if len(addr) > 300 {
			t.Fatalf("%q is longer than 300 bytes", addr)
		}
		host, port, err := net.SplitHostPort(addr)
		if n, perr := strconv.ParseUint(port, 10, 16); err != nil || host == "" || perr != nil || n == 0 || strconv.FormatUint(n, 10) != port {
			t.Fatalf("%q was accepted and is not a host and a port from 1 to 65535: %q %q %v", addr, host, port, err)
		}
		if err := addrIsOneHost(addr); err != nil {
			t.Fatalf("%q was accepted and cannot be dialled: %v", addr, err)
		}
	})
}
