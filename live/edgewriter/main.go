// Command edgewriter is the live tier's edge application: it appends records
// to a local quill log, steadily, until it is killed. It stands in for
// whatever program on an edge host writes the log that quill-ship delivers.
//
//	edgewriter -dir DIR -host NAME -run ID
//
// Each payload names the run, the host, the writer's generation and the
// scenario, then a count and a time, so that a test reading the central log can
// tell whose record it sees, from which history of the edge log it came and in
// which scenario it was written. The generation is the content of the file
// DIR + ".gen", "a" if there is none: a test that restores the log from a copy
// changes it first. The scenario is the content of the file DIR + ".scn",
// read again for every record, "s00" if there is none: the test writes it when
// a scenario, or a phase of one, begins.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/netstar-labs/quill"
)

func main() {
	dir := flag.String("dir", "", "the edge log's directory")
	host := flag.String("host", "", "this host's name, for the payloads")
	run := flag.String("run", "", "the test run, for the payloads")
	every := flag.Duration("every", 5*time.Millisecond, "the pause between records")
	flag.Parse()
	if *dir == "" || *host == "" {
		log.Fatal("usage: edgewriter -dir DIR -host NAME -run ID")
	}
	gen := "a"
	if b, err := os.ReadFile(*dir + ".gen"); err == nil {
		gen = strings.TrimSpace(string(b))
	}
	// The shipper's consumer is declared here, so that it exists, protected,
	// before the shipper first runs (docs/userguide.md).
	l, err := quill.Open(quill.Config{Dir: *dir, Retention: -1, ProtectedConsumers: []string{"relay"}, FlushInterval: 50 * time.Millisecond})
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
	for n := 0; ; n++ {
		scn := "s00"
		if b, err := os.ReadFile(*dir + ".scn"); err == nil && len(strings.Fields(string(b))) == 1 {
			scn = strings.TrimSpace(string(b))
		}
		if _, err := l.Append(fmt.Appendf(nil, "%s %s %s %s %d %d", *run, *host, gen, scn, n, time.Now().UnixNano())); err != nil {
			log.Fatal(err)
		}
		time.Sleep(*every)
	}
}
