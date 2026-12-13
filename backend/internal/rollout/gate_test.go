package rollout

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHandover(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "active")
	ack := make(chan struct{}, 1)
	g := &gate{marker: marker, ready: func() { ack <- struct{}{} }}
	started := make(chan int, 4)
	g.register(func() { started <- 1 })
	g.register(func() { started <- 2 })
	stop := g.watch(time.Millisecond)
	defer stop()
	select {
	case <-started:
		t.Fatal("started before ownership transfer")
	case <-time.After(15 * time.Millisecond):
	}
	if err := os.WriteFile(marker, []byte("active\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 2} {
		select {
		case got := <-started:
			if got != n {
				t.Fatal(got)
			}
		case <-time.After(time.Second):
			t.Fatal("job did not start")
		}
	}
	select {
	case <-ack:
	case <-time.After(time.Second):
		t.Fatal("handover not confirmed")
	}
	stop()
	if len(started) != 0 {
		t.Fatal("job ran twice")
	}
}

func TestLegacyAndCancelledStandby(t *testing.T) {
	var count int
	legacy := &gate{}
	legacy.register(func() { count++ })
	if count != 1 {
		t.Fatal("normal startup changed")
	}
	standby := &gate{marker: filepath.Join(t.TempDir(), "absent")}
	standby.register(func() { count++ })
	stop := standby.watch(time.Millisecond)
	stop()
	if count != 1 {
		t.Fatal("cancelled job was started")
	}
}
