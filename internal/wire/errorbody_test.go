package wire

import (
	"errors"
	"strings"
	"testing"
)

// A code is a short token. The fuzz test found a body of 738 bytes whose code was
// 650 bytes of '&': it decoded, and its re-encoding, with every '&' escaped to six
// bytes, was over MaxErrorBody and did not decode. The code is bounded, as the message is.
func TestACodeLongerThanTheBoundIsNotACode(t *testing.T) {
	long := strings.Repeat("&", maxErrorCode+1)
	if _, err := DecodeError([]byte(`{"version":1,"code":"` + long + `"}`)); !errors.Is(err, ErrMalformed) {
		t.Errorf("a code of %d bytes: %v, want ErrMalformed", len(long), err)
	}
	ok := strings.Repeat("&", maxErrorCode)
	if e, err := DecodeError([]byte(`{"version":1,"code":"` + ok + `"}`)); err != nil || e.Code != ok {
		t.Errorf("a code of %d bytes: %+v, %v", len(ok), e, err)
	}
	// Whatever is encoded decodes: the worst code and message together fit MaxErrorBody.
	body := EncodeError(ErrorBody{Code: long, Message: strings.Repeat("&", 2*maxErrorMessage)})
	if len(body) > MaxErrorBody {
		t.Fatalf("an encoded body of %d bytes is over MaxErrorBody", len(body))
	}
	if _, err := DecodeError(body); err != nil {
		t.Errorf("the encoding of the largest body does not decode: %v", err)
	}
}
