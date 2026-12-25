//go:build integration

package main

import (
	"testing"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

func TestTheDepthAndAgeOfEveryOutboxAreReported(t *testing.T) {
	recording := telemetrytest.Record(t)
	db, err := postgres.Open(ownDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.From(t.Context()).Exec(`INSERT INTO outbox (id, type, payload, headers, created_at)
		VALUES (gen_random_uuid(), 'x', '', '{}', now() - interval '30 seconds'),
		(gen_random_uuid(), 'x', '', '{}', now())`).Error; err != nil {
		t.Fatal(err)
	}
	stop, err := infrastructure.ObserveOutboxes(db)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	depth, age := recording.Points(t, "ds.outbox.depth"), recording.Points(t, "ds.outbox.age")
	if depth["outbox=outbox"] != 2 || depth["outbox=event_outbox"] != 0 || depth["outbox=recovery_requests"] != 0 ||
		len(depth) != 3 {
		t.Errorf("depth %v", depth)
	}
	if age["outbox=outbox"] < 30 || age["outbox=outbox"] > 60 || age["outbox=event_outbox"] != 0 {
		t.Errorf("age %v", age)
	}
}
