package scheduler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/ErdemOzgen/blackdagger/internal/client"
	"github.com/ErdemOzgen/blackdagger/internal/config"
	"github.com/ErdemOzgen/blackdagger/internal/dag"
	"github.com/ErdemOzgen/blackdagger/internal/logger"
)

type Scheduler struct {
	entryReader entryReader
	logDir      string
	stop        chan struct{}
	running     atomic.Bool
	launches    launchGuard
	logger      logger.Logger
}

func New(cfg *config.Config, lg logger.Logger, cli client.Client) *Scheduler {
	return newScheduler(newSchedulerArgs{
		EntryReader: newEntryReader(newEntryReaderArgs{
			Client:  cli,
			DagsDir: cfg.DAGs,
			JobCreator: &jobCreatorImpl{
				WorkDir:    cfg.WorkDir,
				Client:     cli,
				Executable: cfg.Executable,
			},
			Logger: lg,
		}),
		Logger: lg,
		LogDir: cfg.LogDir,
	})
}

type entryReader interface {
	Start(done chan any)
	Read(now time.Time) ([]*entry, error)
}

type entry struct {
	Next      time.Time
	Job       job
	EntryType entryType
	Logger    logger.Logger
}

type job interface {
	GetDAG() *dag.DAG
	Start() error
	Stop() error
	Restart() error
	String() string
}

type entryType int

const (
	entryTypeStart entryType = iota
	entryTypeStop
	entryTypeRestart
)

func (e entryType) String() string {
	switch e {
	case entryTypeStart:
		return "Start"
	case entryTypeStop:
		return "Stop"
	case entryTypeRestart:
		return "Restart"
	default:
		return "Unknown"
	}
}

func (e *entry) Invoke() error {
	if e.Job == nil {
		return nil
	}

	e.Logger.Info(
		"Workflow operation started",
		"operation", e.EntryType.String(),
		"workflow", e.Job.String(),
		"next", e.Next.Format(time.RFC3339),
	)

	switch e.EntryType {
	case entryTypeStart:
		return e.Job.Start()
	case entryTypeStop:
		return e.Job.Stop()
	case entryTypeRestart:
		return e.Job.Restart()
	default:
		return fmt.Errorf("unknown entry type: %v", e.EntryType)
	}
}

type newSchedulerArgs struct {
	EntryReader entryReader
	Logger      logger.Logger
	LogDir      string
}

func newScheduler(args newSchedulerArgs) *Scheduler {
	return &Scheduler{
		entryReader: args.EntryReader,
		logDir:      args.LogDir,
		stop:        make(chan struct{}),
		logger:      args.Logger,
	}
}

func (s *Scheduler) Start(ctx context.Context) error {
	sig := make(chan os.Signal, 1)
	done := make(chan any)
	defer close(done)

	s.running.Store(true)
	s.entryReader.Start(done)
	defer signal.Stop(sig)

	signal.Notify(
		sig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT,
	)

	go func() {
		select {
		case <-done:
			return
		case <-sig:
			s.Stop()
		case <-ctx.Done():
			s.Stop()
		}
	}()

	s.start()

	return nil
}

func (s *Scheduler) start() {
	// TODO: refactor this to use a ticker
	t := now().Truncate(time.Minute)
	timer := time.NewTimer(0)

	for {
		select {
		case <-timer.C:
			s.run(t)
			t = s.nextTick(t)
			_ = timer.Stop()
			timer.Reset(t.Sub(now()))
		case <-s.stop:
			timer.Stop()
			return
		}
	}
}

func (s *Scheduler) run(now time.Time) {
	entries, err := s.entryReader.Read(now.Add(-time.Second))
	if err != nil {
		s.logger.Error("Scheduler failed to read workflow entries", "error", err)
		return
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Next.Before(entries[j].Next)
	})
	for _, e := range entries {
		t := e.Next
		if t.After(now) {
			break
		}
		go func(e *entry) {
			if e.Job != nil && e.EntryType == entryTypeStart {
				if d := e.Job.GetDAG(); d != nil && d.Location != "" {
					reason := s.launches.begin(d.Location, e.Next)
					if reason != "" {
						s.logger.Info("Launch skipped", "reason", reason)
						return
					}
					defer s.launches.finish(d.Location)
				}
			}
			if err := e.Invoke(); err != nil {
				if errors.Is(err, errJobFinished) {
					s.logger.Info("Workflow is already finished", "workflow", e.Job)
				} else if errors.Is(err, errJobRunning) {
					s.logger.Info("Workflow is already running", "workflow", e.Job)
				} else {
					s.logger.Error(
						"Workflow execution failed",
						"workflow", e.Job,
						"operation", e.EntryType.String(),
						"error", err,
					)
				}
			}
		}(e)
	}
}

func (s *Scheduler) nextTick(now time.Time) time.Time {
	next := now.Add(time.Minute).Truncate(time.Minute)
	_, before := now.Zone()
	_, after := next.Zone()
	if after > before && s.logger != nil {
		s.logger.Info("Schedule gap", "reason", "NONEXISTENT_LOCAL_TIME", "seconds", after-before)
	}
	return next
}

func (s *Scheduler) Stop() {
	if !s.running.Swap(false) {
		return
	}
	if s.stop != nil {
		close(s.stop)
	}

	s.logger.Info("Scheduler stopped")
}

var (
	fixedTime time.Time
	timeLock  sync.RWMutex
)

// setFixedTime sets the fixed time.
// This is used for testing.
func setFixedTime(t time.Time) {
	timeLock.Lock()
	defer timeLock.Unlock()
	fixedTime = t
}

// now returns the current time.
func now() time.Time {
	timeLock.RLock()
	defer timeLock.RUnlock()
	if fixedTime.IsZero() {
		return time.Now()
	}
	return fixedTime
}
