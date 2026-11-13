// Package testhook holds what this module's own tests need to reach across
// packages. Nothing outside the module can import it.
package testhook

import "crypto/x509"

// RootCAs, when a test sets it, is added to the roots a client verifies a
// relay's certificate against. Verification itself is never weakened: the
// chain, the name and the validity period are checked as always. It lets the
// tests of one package talk to a test relay through another package's client.
// It goes when authentication gives the client its pins.
var RootCAs *x509.CertPool
