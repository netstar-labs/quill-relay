// Command consumer reads a relay topic as a named consumer and keeps its
// place on the relay.
//
//	consumer KEYFILE TOPIC NAME
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
)

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: consumer KEYFILE TOPIC NAME")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	c, err := client.Dial(client.Options{Identity: os.Args[1]})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	// Taking the consumer takes its lease: one client at a time holds it. The
	// library renews the lease while the Consumer is open.
	cons, err := c.Reader(os.Args[2]).Consumer(os.Args[3], quill.ConsumerOptions{})
	if errors.Is(err, client.ErrLeaseHeld) {
		log.Fatal("another client holds this consumer: ", err)
	}
	if err != nil {
		log.Fatal(err)
	}
	defer cons.Close()
	fmt.Printf("reading from %d\n", cons.Offset())

	for {
		// Follow starts at the committed offset and waits for more.
		for rec, err := range cons.Follow(ctx) {
			var gap *quill.GapError
			switch {
			case errors.As(err, &gap):
				// The relay no longer has these records. That is reported, never
				// skipped: this program notes it and moves past.
				fmt.Printf("records %d to %d are gone\n", gap.From, gap.To)
				if err := cons.Commit(gap.To + 1); err != nil {
					log.Fatal(err)
				}
			case ctx.Err() != nil:
				return
			case err != nil:
				log.Fatal(err)
			default:
				fmt.Printf("%d from %s: %s\n", rec.Seq, rec.Principal, rec.Payload)
				// Commit after handling: at-least-once. A crash before this line
				// shows the record again next time.
				if err := cons.Commit(rec.Seq + 1); err != nil {
					log.Fatal(err)
				}
			}
		}
		if ctx.Err() != nil {
			return
		}
	}
}
