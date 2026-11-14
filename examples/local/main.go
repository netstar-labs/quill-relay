// Command local reads a relay topic on the relay's own host, with quill and
// no network: a topic is an ordinary quill log whose records are envelopes.
//
//	local TOPICDIR
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/envelope"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: local TOPICDIR")
	}
	// A reader takes no lock the relay needs: it can run beside the relay.
	r, err := quill.OpenReader(os.Args[1], quill.ReaderOptions{})
	if err != nil {
		log.Fatal(err)
	}
	defer r.Close()
	err = r.ScanAll(func(rec quill.Record) bool {
		e, err := envelope.Decode(rec.Payload)
		if err != nil {
			log.Fatalf("record %d is not an envelope: %v", rec.Seq, err)
		}
		fmt.Printf("%d\t%s\t%x:%d\t%q\n", rec.Seq, e.Principal, e.StreamID[:4], e.StreamSeq, e.Payload)
		return true
	})
	if err != nil {
		log.Fatal(err)
	}
}
