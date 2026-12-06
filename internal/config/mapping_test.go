package config

import (
	"bytes"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/server"
)

// mapped is a configuration file that gives every field that File.Server,
// File.ServerTopics and File.ServerLimits map a value of its own: no two numbers
// of one type are equal, and every duration differs, so that a field sent to
// another field's place (a pair that reads alike, such as stream_idle and
// checkpoint_interval, or max_bytes and min_free_bytes) cannot give the same
// answer as the right mapping.
const mapped = `{
  "listen": "0.0.0.0:7443", "root": "/srv/quill-relay", "key": "/etc/relay.key", "access": "/etc/access.json",
  "topics": {
    "events": {
      "retention": "41h", "segment_bytes": 1000001, "segment_max_age": "43m", "max_bytes": 1000002,
      "max_records": 1000003, "min_free_bytes": 1000004, "max_payload_bytes": 65537, "max_batch_bytes": 2097153,
      "protected_consumers": ["billing", "audit"], "consumer_ttl": "47h"
    }
  },
  "limits": {
    "body_bytes": 101, "records": 102, "concurrent": 103, "per_principal": 104, "slot_wait": "105s", "conns": 106, "conns_per_address": 107,
    "auth_timeout": "108s", "enrol_attempts": 109, "enrol_attempts_per_address": 110, "read_records": 111, "read_bytes": 112,
    "wait": "113s", "waiting": 114, "waiting_per_principal": 115, "lease": "116s", "leases_per_principal": 117, "leases": 118,
    "consumers_per_topic": 119, "consumers_per_principal": 120,
    "header_timeout": "121s", "read_timeout": "122s", "write_timeout": "123s", "idle_timeout": "124s"
  },
  "streams_per_principal": 31, "stream_idle": "32m", "stream_ttl": "33h", "checkpoint_interval": "34s"
}`

// Every field the file maps into the server's configuration lands in its own
// field of the server's configuration, of the topic's quill configuration and of
// the server's limits (A7 second reader, Y-24). The two that reached no test
// were crossed by a mutant and nothing failed: stream_idle with
// checkpoint_interval in File.Server, and max_bytes with min_free_bytes in
// File.ServerTopics. Each assertion names one field, so the failure names which
// one moved.
func TestEveryFieldTheFileMapsLandsInItsOwnDestinationFieldOfTheServerConfig(t *testing.T) {
	f, err := Load(write(t, mapped))
	if err != nil {
		t.Fatal(err)
	}
	var serverLog, quillLog bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&serverLog, nil))
	quillLogger := slog.New(slog.NewTextHandler(&quillLog, nil))
	sc := f.Server(logger, quillLogger)

	// File.Server.
	for _, c := range []struct {
		field     string
		got, want any
	}{
		{"Root", sc.Root, "/srv/quill-relay"},
		{"StreamsPerPrincipal", sc.StreamsPerPrincipal, 31},
		{"StreamIdle", sc.StreamIdle, 32 * time.Minute},
		{"StreamTTL", sc.StreamTTL, 33 * time.Hour},
		{"CheckpointInterval", sc.CheckpointInterval, 34 * time.Second},
		{"Logger", sc.Logger, logger},
	} {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("server.Config.%s = %v, want %v", c.field, c.got, c.want)
		}
	}
	if sc.Authenticator != nil || sc.Authorizer != nil {
		t.Errorf("server.Config has an Authenticator or Authorizer: the file has none to give")
	}

	// File.ServerTopics, as File.Server returns it and as it is called alone.
	for how, topics := range map[string][]server.Topic{"Server().Topics": sc.Topics, "ServerTopics": f.ServerTopics(quillLogger)} {
		if len(topics) != 1 || topics[0].Name != "events" {
			t.Fatalf("%s = %+v, want the one topic, events", how, topics)
		}
		lc := topics[0].Log
		for _, c := range []struct {
			field     string
			got, want any
		}{
			{"Retention", lc.Retention, 41 * time.Hour},
			{"SegmentBytes", lc.SegmentBytes, int64(1000001)},
			{"SegmentMaxAge", lc.SegmentMaxAge, 43 * time.Minute},
			{"MaxBytes", lc.MaxBytes, int64(1000002)},
			{"MaxRecords", lc.MaxRecords, int64(1000003)},
			{"MinFreeBytes", lc.MinFreeBytes, int64(1000004)},
			{"MaxPayloadBytes", lc.MaxPayloadBytes, 65537},
			{"MaxBatchBytes", lc.MaxBatchBytes, 2097153},
			{"ConsumerTTL", lc.ConsumerTTL, 47 * time.Hour},
		} {
			if !reflect.DeepEqual(c.got, c.want) {
				t.Errorf("%s: quill.Config.%s = %v, want %v", how, c.field, c.got, c.want)
			}
		}
		if !slices.Equal(lc.ProtectedConsumers, []string{"billing", "audit"}) {
			t.Errorf("%s: quill.Config.ProtectedConsumers = %v, want [billing audit]", how, lc.ProtectedConsumers)
		}
		// The topic's log writes to the quill logger, with the topic's name, and never to the server's.
		serverLog.Reset()
		quillLog.Reset()
		lc.Logger.Info("probe")
		if got := quillLog.String(); !strings.Contains(got, "topic=events") || serverLog.Len() != 0 {
			t.Errorf("%s: quill.Config.Logger wrote %q to the quill logger and %q to the server's, want the first to carry topic=events and the second nothing", how, got, serverLog.String())
		}
	}

	// File.ServerLimits, as File.Server returns it and as it is called alone.
	want := server.Limits{
		BodyBytes: 101, Records: 102, Concurrent: 103, PerPrincipal: 104, SlotWait: 105 * time.Second,
		Conns: 106, ConnsPerAddress: 107, AuthTimeout: 108 * time.Second,
		EnrolAttempts: 109, EnrolAttemptsPerAddress: 110,
		ReadRecords: 111, ReadBytes: 112, Wait: 113 * time.Second, Waiting: 114, WaitingPerPrincipal: 115,
		Lease: 116 * time.Second, LeasesPerPrincipal: 117, Leases: 118,
		ConsumersPerTopic: 119, ConsumersPerPrincipal: 120,
		HeaderTimeout: 121 * time.Second, ReadTimeout: 122 * time.Second, WriteTimeout: 123 * time.Second, IdleTimeout: 124 * time.Second,
	}
	wv, gv := reflect.ValueOf(want), reflect.ValueOf(f.ServerLimits())
	for i := range wv.NumField() {
		if name := wv.Type().Field(i).Name; !reflect.DeepEqual(gv.Field(i).Interface(), wv.Field(i).Interface()) {
			t.Errorf("ServerLimits: server.Limits.%s = %v, want %v", name, gv.Field(i).Interface(), wv.Field(i).Interface())
		}
	}
	if sc.Limits != want {
		t.Errorf("Server().Limits differs from the limits the file gives:\n got %+v\nwant %+v", sc.Limits, want)
	}
	// A field of server.Limits this test does not name would be one it cannot see.
	nonZero(t, "want", want)
}
