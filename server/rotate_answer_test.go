package server

import (
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// The answer to a rotation says when its secret stops working (five minutes from
// now) and how long the old key keeps working once the new one is bound (the
// configured grace, a day when none is configured), in seconds.
func TestTheRotateAnswerSaysWhenTheSecretExpiresAndTheGrace(t *testing.T) {
	for _, c := range []struct {
		name  string
		grace time.Duration // what the relay is configured with
		want  int64         // grace_s
	}{
		{"a configured grace of an hour", time.Hour, 3600},
		{"no grace configured: the default of a day", 0, 86400},
	} {
		t.Run(c.name, func(t *testing.T) {
			k := startKeyed(t, `{"edge-07":`+everything+`}`, func(cfg *Config, kc *KeysConfig) {
				roomy(cfg, kc)
				kc.Grace = c.grace
			})
			path, _ := k.client("edge-07")
			status, _, body := k.call(k.http(certOf(t, path), false), "POST", "/v1/keys/rotate", nil)
			if status != 200 {
				t.Fatalf("rotate: %d %s", status, body)
			}
			got, err := wire.DecodeControl[wire.RotateResponse](body)
			if err != nil {
				t.Fatalf("%v: %s", err, body)
			}
			if got.GraceSeconds != c.want {
				t.Errorf("grace_s = %d, want %d", got.GraceSeconds, c.want)
			}
			if want := k.clock.Now().Unix() + 300; got.Expires != want {
				t.Errorf("expires = %d, want %d (now + 5 minutes)", got.Expires, want)
			}
		})
	}
}

// A rotation's secret works for the five minutes the answer promises, and not
// after them.
func TestARotationSecretIsRedeemableForFiveMinutes(t *testing.T) {
	k := startKeyed(t, `{"edge-07":`+everything+`}`, roomy)
	// A key that has rotated is retiring and cannot start another: one key for each rotation.
	rotate := func() string {
		t.Helper()
		path, _ := k.client("edge-07")
		status, _, body := k.call(k.http(certOf(t, path), false), "POST", "/v1/keys/rotate", nil)
		if status != 200 {
			t.Fatalf("rotate: %d %s", status, body)
		}
		got, err := wire.DecodeControl[wire.RotateResponse](body)
		if err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		return got.Secret
	}
	// redeem presents the secret over a connection made with a key of its own.
	redeem := func(secret string) (int, []byte) {
		t.Helper()
		cert, _ := keystest.NewCert()
		status, _, body := k.call(k.http(cert, false), "POST", "/v1/enrol", wire.EnrolRequest{Secret: secret})
		return status, body
	}

	secret := rotate()
	k.clock.Advance(299)
	if status, body := redeem(secret); status != 200 {
		t.Fatalf("the secret 299 s after it was given: %d %s", status, body)
	}
	secret = rotate()
	k.clock.Advance(301)
	status, body := redeem(secret)
	if e, _ := wire.DecodeError(body); status != 403 || e.Code != wire.CodeEnrolRefused {
		t.Fatalf("the secret 301 s after it was given: %d %s", status, body)
	}
}
