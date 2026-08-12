package scheduler

import (
	"sync"
	"time"
)

type Job struct {
	Name     string
	Interval time.Duration
	Task     func()
}

type Scheduler struct {
	mu   sync.RWMutex
	jobs []Job
	stop chan struct{}
}

func New() *Scheduler {
	return &Scheduler{
		jobs: make([]Job, 0),
		stop: make(chan struct{}),
	}
}

func (s *Scheduler) Register(job Job) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.jobs = append(s.jobs, job)
}

func (s *Scheduler) Start() {

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, job := range s.jobs {

		j := job

		go func() {

			ticker := time.NewTicker(j.Interval)
			defer ticker.Stop()

			for {
				select {

				case <-ticker.C:
					if j.Task != nil {
						j.Task()
					}

				case <-s.stop:
					return
				}
			}

		}()
	}
}

func (s *Scheduler) Stop() {
	close(s.stop)
}
