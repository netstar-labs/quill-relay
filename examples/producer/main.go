// Command producer appends records to a relay topic from a program.
//
//	producer KEYFILE TOPIC COUNT
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/netstar-labs/quill-relay/client"
)

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: producer KEYFILE TOPIC COUNT")
	}
	count, err := strconv.Atoi(os.Args[3])
	if err != nil {
		log.Fatal(err)
	}
	c, err := client.Dial(client.Options{Identity: os.Args[1]})
	if err != nil {
		log.Fatal(err)
	}
	// Close delivers what is still buffered, and says so if it could not.
	defer func() {
		if err := c.Close(); err != nil {
			log.Fatal(err)
		}
	}()

	p := c.Topic(os.Args[2])
	var last uint64
	for i := range count {
		// Append buffers and returns at once. The producer sends in batches and
		// retries on its own; a retry is never stored twice.
		last, err = p.Append(fmt.Appendf(nil, "record %d at %s", i, time.Now().Format(time.RFC3339)))
		if err != nil {
			// ErrBackpressure: the relay is not acknowledging and the buffer is
			// full. Nothing was buffered; this program gives up.
			log.Fatal(err)
		}
	}
	// Sync returns when the relay has made everything up to last durable. An
	// error here means unknown, not lost.
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := p.Sync(ctx, last); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d records are durable on the relay, stream %x\n", last, p.StreamID())
}
