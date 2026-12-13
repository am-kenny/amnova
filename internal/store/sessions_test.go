package store

import (
	"testing"
	"time"
)

func TestSessions(t *testing.T) {
	sessions := mustMigrate(t).Sessions()
	t.Cleanup(sessions.StopCleanup)

	if err := sessions.Commit("token", []byte("data"), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	data, found, err := sessions.Find("token")
	if err != nil || !found || string(data) != "data" {
		t.Errorf("Find = %q, %v, %v, want data, true, nil", data, found, err)
	}
}
