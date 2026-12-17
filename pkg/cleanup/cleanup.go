package cleanup

import (
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/liamg/traitor/pkg/logger"
)

// Restorer runs cleanup steps when an exploit finishes, and also if the process
// is terminated (SIGTERM) part way through, so the system is left as it was
// found. SIGINT is deliberately not trapped: it is commonly used inside the
// root shell an exploit drops the user into, where it should reach the shell
// rather than tear down the session.
type Restorer struct {
	log   logger.Logger
	mu    sync.Mutex
	tasks []task
	done  bool
	sig   chan os.Signal
}

type task struct {
	desc string
	fn   func() error
}

// New returns a Restorer already watching for SIGTERM. Run should be called
// (usually deferred) once the exploit is finished.
func New(log logger.Logger) *Restorer {
	r := &Restorer{
		log: log,
		sig: make(chan os.Signal, 1),
	}
	signal.Notify(r.sig, syscall.SIGTERM)
	go func() {
		if _, ok := <-r.sig; ok {
			r.Run()
			os.Exit(143) // 128 + SIGTERM
		}
	}()
	return r
}

// Add registers a cleanup step. desc completes the sentence "could not <desc>"
// in the warning shown if the step fails. Steps run in reverse order.
func (r *Restorer) Add(desc string, fn func() error) {
	r.mu.Lock()
	r.tasks = append(r.tasks, task{desc: desc, fn: fn})
	r.mu.Unlock()
}

// Run executes the registered steps in reverse order, once. A step that fails
// is logged so the user knows what to finish cleaning up by hand.
func (r *Restorer) Run() {
	r.mu.Lock()
	if r.done {
		r.mu.Unlock()
		return
	}
	r.done = true
	tasks := r.tasks
	signal.Stop(r.sig)
	close(r.sig)
	r.mu.Unlock()

	for i := len(tasks) - 1; i >= 0; i-- {
		if err := tasks[i].fn(); err != nil {
			r.log.Warn("could not %s: %s - clean up manually", tasks[i].desc, err)
		}
	}
}
