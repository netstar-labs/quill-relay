// Command edgewriter is the live tier's edge application: it appends records
// to a local quill log, steadily, until it is killed. It stands in for
// whatever program on an edge host writes the log that quill-ship delivers.
//
//	edgewriter -dir DIR -host NAME -run ID
//
// Each payload names the run, the host and the writer's generation, so that a
// test reading the central log can tell whose record it sees and from which
// history of the edge log it came. The generation is the content of the file
// DIR + ".gen", "a" if there is none: a test that restores the log from a copy
// changes it first.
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
		if _, err := l.Append(fmt.Appendf(nil, "%s %s %s %d %d", *run, *host, gen, n, time.Now().UnixNano())); err != nil {
			log.Fatal(err)
		}
		time.Sleep(*every)
	}
}
