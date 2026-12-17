package cron

import (
	"context"
	"sync/atomic"
	"time"
)

// Event represents an event of a cron job.
type Event string

const (
	EventJobRun      Event = "JobRun"      // EventJobRun is triggered when a job is scheduled to run.
	EventJobAccepted Event = "JobAccepted" // EventJobAccepted is triggered when a job is accepted into the job queue.
	EventJobDeclined Event = "JobDeclined" // EventJobDeclined is triggered when a job is declined because the max concurrency limit has been reached.
	EventJobStarted  Event = "JobStarted"  // EventJobStarted is triggered just before [Config.JobFunc] is called.
	EventJobExited   Event = "JobExited"   // EventJobExited is triggered just after [Config.JobFunc] returns.
	EventJobFailed   Event = "JobFailed"   // EventJobFailed is triggered each time [Config.JobFunc] returns an error, including retries. It is triggered before [EventJobExited].
	EventJobPanicked Event = "JobPanicked" // EventJobPanicked is triggered when [Config.JobFunc] panics. It is triggered before [EventJobExited].
)

// Config is the configuration for the [Cron].
type Config struct {
	// Crontab is the cron expression.
	// See [Parse] for the syntax.
	Crontab string
	// MaxConcurrency is the maximum number of
	// JobFunc calls that can run concurrently.
	// Values should be 1, 2, ...
	// 1 means only one job runs at a time.
	// If less than 1, 1 is used.
	MaxConcurrency int
	// MaxRetry is the maximum number of retries
	// when the JobFunc returns a non-nil error.
	// Values should be 0, 1, 2, ...
	// 0 means no retry. If less than 0, 0 is used.
	MaxRetry int
	// JobFunc is the job to run.
	JobFunc func(context.Context) error
	// WithContext provides the context passed to [Config.JobFunc].
	// It is called once per run and is not called again on retries.
	// [context.Background] is used when WithContext is nil.
	WithContext func() context.Context
	// EventHook is a function that receives [Event]s.
	// The [Event] is passed as the first argument.
	// Additional information, such as an error, is passed
	// through a depending on the event type.
	// 	- For EventJobFailed: the error is given as a[0].
	// 	- For EventJobPanicked: the recovered value is given as a[0].
	EventHook func(e Event, a ...any)
}

// NewCron returns a new instance of [Cron].
// JobFunc must not be nil; otherwise, the returned Cron panics when it runs a job.
func NewCron(c *Config) (*Cron, error) {
	ct, err := Parse(c.Crontab)
	if err != nil {
		return nil, err
	}
	return &Cron{
		cron:      ct,
		stop:      make(chan struct{}, 1),
		timeAfter: time.After,
		runner: &runner{
			maxRetry:    max(0, c.MaxRetry),
			queue:       make(chan struct{}, max(1, c.MaxConcurrency)),
			jobFunc:     c.JobFunc,
			withContext: c.WithContext,
			eventFunc:   c.EventHook,
		},
	}, nil
}

// Cron schedules and runs jobs based on [Crontab].
type Cron struct {
	// started reports whether the cron has been started.
	// It prevents the cron from being started more than once at a time.
	started atomic.Bool
	cron    *Crontab
	runner  *runner
	// stop receives a stop request from Stop.
	// It has a buffer of 1, so Stop never blocks and
	// the request is kept until Start receives it.
	// It is created in NewCron and never replaced.
	stop      chan struct{}
	timeAfter func(time.Duration) <-chan time.Time
}

// WithTimeAfterFunc replaces the internal wait function.
func (c *Cron) WithTimeAfterFunc(timeAfter func(time.Duration) <-chan time.Time) {
	c.timeAfter = timeAfter
}

// WithTimeFunc replaces the internal clock.
func (c *Cron) WithTimeFunc(timeNow func() time.Time) {
	c.cron.WithTimeFunc(timeNow)
}

// Start starts the cron.
// Only one scheduling loop can run at a time.
// Calling Start multiple times does not start multiple loops.
// If the next scheduled time is 10 minutes or more away,
// the internal timer is recalibrated after 95% of the wait time has elapsed.
// For example, if a job is scheduled 10 minutes from now,
// the cron recalibrates the timer after 9 minutes 30 seconds.
// Start blocks until [Cron.Stop] is called. Run it in a new goroutine
// if blocking is not desired, as shown below.
// The cron can be started again after Start returns.
//
//	cron, _ := cron.NewCron(.....)
//	go cron.Start()
func (c *Cron) Start() {
	if c.started.Swap(true) {
		return // Already running.
	}
	defer c.started.Store(false)

	for {
		now := c.cron.Now()
		next := c.cron.NextAfter(now)
		wait := min(next.Sub(now), time.Hour)
		calibrate := false
		if wait >= 10*time.Minute {
			calibrate = true // Calibrate time after 95% of it.
			wait = 95 * wait / 100
		}
		select {
		case <-c.timeAfter(wait):
			if calibrate {
				continue
			}
		case <-c.stop:
			return
		}
		select {
		case <-c.stop:
			// The timer and Stop may be ready at the same time and
			// select chooses one at random. Do not run a job after Stop.
			return
		default:
		}
		c.runner.Run() // Run must not block.
	}
}

// Stop stops scheduling new jobs.
// It does not stop jobs that are already running.
// It never blocks and can be called multiple times.
// If Stop is called while [Cron.Start] is not running,
// the next Start returns immediately. This makes the following code
// work even if Stop is called before Start actually starts.
//
//	go cron.Start()
//	cron.Stop()
func (c *Cron) Stop() {
	select {
	case c.stop <- struct{}{}:
	default: // A stop request is already pending.
	}
}

// runner runs jobFunc and controls
// concurrency and retries.
type runner struct {
	queue       chan struct{}
	maxRetry    int
	jobFunc     func(context.Context) error
	withContext func() context.Context
	eventFunc   func(Event, ...any)
}

func (r *runner) onEvent(e Event, a ...any) {
	if r.eventFunc == nil {
		return
	}
	r.eventFunc(e, a...)
}

func (r *runner) Run() {
	r.onEvent(EventJobRun)

	select {
	case r.queue <- struct{}{}:
		r.onEvent(EventJobAccepted)
	default:
		r.onEvent(EventJobDeclined)
		return // Max concurrency exceeded.
	}

	go func() { // Run the job.
		r.onEvent(EventJobStarted)
		defer func() {
			<-r.queue // Release the slot.
		}()
		defer func() {
			if rec := recover(); rec != nil {
				r.onEvent(EventJobPanicked, rec)
			}
			r.onEvent(EventJobExited)
		}()
		ctx := context.Background()
		if r.withContext != nil {
			ctx = r.withContext()
		}
		for range r.maxRetry + 1 {
			err := r.jobFunc(ctx)
			if err == nil {
				return
			}
			r.onEvent(EventJobFailed, err)
		}
	}()
}
