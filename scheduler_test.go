package gocron

import (
	"sync"
	"testing"
	"time"
)

func TestScheduler_SelfRemoveAndReschedule_NoDeadlock(t *testing.T) {
	s := NewScheduler(time.UTC)

	var wg sync.WaitGroup
	wg.Add(1)

	var job *Job
	var err error
	job, err = s.Every(10 * time.Millisecond).Do(func() {
		s.RemoveByReference(job)

		_, err2 := s.Every(10 * time.Millisecond).Do(func() {
			wg.Done()
		})
		if err2 != nil {
			t.Errorf("failed to schedule new job: %v", err2)
		}
	})
	if err != nil {
		t.Fatalf("failed to schedule initial job: %v", err)
	}

	s.StartAsync()
	defer s.Stop()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Test timed out: Deadlock detected during self-removal and rescheduling")
	}
}