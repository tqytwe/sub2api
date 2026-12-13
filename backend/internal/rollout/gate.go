// Package rollout defers singleton jobs until the previous process has exited.
// Registration is synchronous during application wiring, before Watch is called.
package rollout

import (
	"fmt"
	"os"
	"time"
)

type gate struct {
	marker string
	jobs   []func()
	ready  func()
}

var process = gate{marker: os.Getenv("ROLLOUT_ACTIVE_FILE"), ready: func() { fmt.Println("ROLLOUT_JOBS_STARTED") }}

func Managed() bool          { return process.marker != "" }
func Singleton(start func()) { process.register(start) }
func Watch() func()          { return process.watch(250 * time.Millisecond) }

func (g *gate) register(start func()) {
	if g.marker == "" {
		start()
		return
	}
	g.jobs = append(g.jobs, start)
}

// The release controller mounts a read-only directory per slot. A marker is
// created only after drain and removal of the previous container. A standby
// cancelled during rollback must never start work during shutdown.
func (g *gate) watch(interval time.Duration) func() {
	if g.marker == "" {
		return func() {}
	}
	cancel, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			if data, err := os.ReadFile(g.marker); err == nil && string(data) == "active\n" {
				for _, start := range g.jobs {
					select {
					case <-cancel:
						return
					default:
						start()
					}
				}
				if g.ready != nil {
					g.ready()
				}
				return
			}
			select {
			case <-cancel:
				return
			case <-ticker.C:
			}
		}
	}()
	return func() {
		select {
		case <-cancel:
		default:
			close(cancel)
		}
		<-done
	}
}
