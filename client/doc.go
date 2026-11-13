// Package client is the network client of a relay: a Producer that buffers
// records into one stream and retries until they are acknowledged as durable, and
// a Reader and Consumer with the shapes of quill's own, over the network.
//
// It refuses any endpoint that is not https.
package client
