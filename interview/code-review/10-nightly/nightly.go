// Package nightly runs jobs once per day, at an hour that each job chooses, in the time zone
// of the office.
package nightly

import (
	"log"
	"sync"
	"time"
)

type Job struct {
	Name string
	Hour int // 0 to 23
	Run  func() error

	lastRun time.Time
}

type Scheduler struct {
	mu   sync.RWMutex
	jobs map[string]*Job
	zone *time.Location
}

func New(zone string) *Scheduler {
	loc, _ := time.LoadLocation(zone)
	return &Scheduler{jobs: map[string]*Job{}, zone: loc}
}

// Add adds a job, or replaces the one with the same name.
func (s *Scheduler) Add(j *Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[j.Name] = j
}

// Start runs the jobs in the background.
func (s *Scheduler) Start() {
	go func() {
		for now := range time.Tick(time.Hour) {
			s.tick(now)
		}
	}()
}

func (s *Scheduler) tick(now time.Time) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, j := range s.jobs {
		if now.Hour() != j.Hour || now.Sub(j.lastRun) < 24*time.Hour {
			continue
		}
		if err := j.Run(); err != nil {
			log.Printf("%s: %v", j.Name, err)
			continue
		}
		j.lastRun = time.Now()
	}
}
