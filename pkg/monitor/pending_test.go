package monitor

import (
	"log/slog"
	"testing"
	"time"
)

// A port that opens and closes inside the debounce window must not stay
// pending, or every debounce tick re-reads the socket tables for it forever.
func TestSystemMonitorDropsPendingPortThatClosed(t *testing.T) {
	m := NewSystemMonitor(slog.Default(), time.Second)
	m.pendingPorts["1:tcp"] = time.Now().Add(-time.Second) // port 1 is not listening

	m.processPendingPorts()

	if n := len(m.pendingPorts); n != 0 {
		t.Fatalf("pendingPorts has %d entries after the port closed, want 0", n)
	}
}

func TestMonitorDropsPendingPortThatClosed(t *testing.T) {
	m := New(1<<22, slog.Default()) // PID with no /proc entry: falls back to system tables
	m.pendingPorts[1] = time.Now().Add(-time.Second)

	m.processPendingPorts()

	if n := len(m.pendingPorts); n != 0 {
		t.Fatalf("pendingPorts has %d entries after the port closed, want 0", n)
	}
}
