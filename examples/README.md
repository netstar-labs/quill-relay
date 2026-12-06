# Examples

Three small programs. `producer` and `consumer` each take the path of a key file made by `quill-relay enrol`
([introduction](../docs/introduction.md)); the relay's address is in the key file. `local` takes a topic directory.
`go test ./examples/` builds the three and runs them as below against a relay in the test's process.

| Program | Shows |
|---|---|
| [`producer`](producer/main.go) | Appending from a program: buffered appends, and `Sync` to know they are durable |
| [`consumer`](consumer/main.go) | Reading as a named consumer: follow, handle, commit; a gap that is reported, not skipped |
| [`local`](local/main.go) | Reading a topic on the relay host with quill itself, and decoding the envelope |

```sh
GOWORK=off go run ./examples/producer edge.key events 1000
GOWORK=off go run ./examples/consumer reader.key events demo
GOWORK=off go run ./examples/local /var/lib/quill-relay/events
```
