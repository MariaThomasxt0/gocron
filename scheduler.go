package gocron

import (
	"sync"
	"time"
)

type Job struct {
	s        *Scheduler
	interval time.Duration
	jobFunc  interface{}
	params   []interface{}
	stop     chan struct{}
}

type Scheduler struct {
	mu       sync.RWMutex
	jobs     []*Job
	loc      *time.Location
	stop     chan struct{}
	interval time.Duration
}

func NewScheduler(loc *time.Location) *Scheduler {
	return &Scheduler{
		loc:  loc,
		stop: make(chan struct{}),
	}
}

func (s *Scheduler) Every(interval time.Duration) *Scheduler {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interval = interval
	return s
}

func (s *Scheduler) Do(jobFunc interface{}, params ...interface{}) (*Job, error) {
	s.mu.Lock()
	interval := s.interval
	if interval == 0 {
		interval = 10 * time.Millisecond
	}
	job := &Job{
		s:        s,
		interval: interval,
		jobFunc:  jobFunc,
		params:   params,
		stop:     make(chan struct{}),
	}
	s.jobs = append(s.jobs, job)
	s.mu.Unlock()

	// If scheduler is already running, start this job asynchronously without holding lock
	go s.runJob(job)

	return job, nil
}

func (s *Scheduler) RemoveByReference(job *Job) error {
	s.mu.Lock()
	found := false
	var index int
	for i, j := range s.jobs {
		if j == job {
			found = true
			index = i
			break
		}
	}
	if found {
		s.jobs = append(s.jobs[:index], s.jobs[index+1:]...)
	}
	s.mu.Unlock()

	if found {
		close(job.stop)
	}
	return nil
}

func (s *Scheduler) StartAsync() {
	s.mu.Lock()
	jobsCopy := make([]*Job, len(s.jobs))
	copy(jobsCopy, s.jobs)
	s.mu.Unlock()

	for _, job := range jobsCopy {
		go s.runJob(job)
	}
}

func (s *Scheduler) Stop() {
	close(s.stop)
}

func (s *Scheduler) runJob(job *Job) {
	ticker := time.NewTicker(job.interval)
	defer ticker.Stop()

	for {
		select {
		case <-job.stop:
			return
		case <-s.stop:
			return
		case <-ticker.C:
			if fn, ok := job.jobFunc.(func()); ok {
				fn()
			}
			return
		}
	}
}