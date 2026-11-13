// Package ship delivers one edge quill log to a relay. It tails the log with
// quill.OpenReader as a protected consumer, uses the edge log's ID as the stream
// ID and the edge sequence as the stream sequence, and commits its offset only
// after the relay acknowledges. A deletion on the edge is shipped as a gap; an
// edge restored from an older copy stops the shipper until an explicit reset.
package ship
