package service

import "github.com/Nomijah/TimeTracker/internal/timer"

// TimerService is the start/stop timer. It only hands calls to timer.Manager,
// which holds the rules (see the timer package).
type TimerService struct {
	m *timer.Manager
}

// NewTimerService returns a TimerService.
func NewTimerService(m *timer.Manager) *TimerService {
	return &TimerService{m: m}
}

// Current returns the running timer, or nothing if none is running.
func (s *TimerService) Current() (*timer.Running, error) { return s.m.Current() }

// Start starts a timer on a project. startAt is empty to start now, or a time
// earlier today to start from, as typed: "9", "9:30" or "09:30".
func (s *TimerService) Start(projectID int64, note, startAt string) (timer.Running, error) {
	return s.m.StartFrom(projectID, note, startAt)
}

// Pause stops counting time without ending the timer. The time so far is kept
// and counts when the timer stops.
func (s *TimerService) Pause() (timer.Running, error) { return s.m.Pause() }

// Resume starts counting again on a paused timer.
func (s *TimerService) Resume() (timer.Running, error) { return s.m.Resume() }

// Stop stops the timer and saves what it measured as entries (one per day it
// covers; with pauses, one per stretch worked). A timer with under a minute of
// work in each stretch saves nothing.
func (s *TimerService) Stop() (timer.StopResult, error) { return s.m.Stop() }

// Discard throws the timer away without saving anything.
func (s *TimerService) Discard() error { return s.m.Discard() }

// KeepRunning answers "keep it running?" with yes for the midnight that has
// just passed.
func (s *TimerService) KeepRunning() error { return s.m.KeepRunning() }

// StopAtMidnight stops a timer that ran past midnight as of that midnight: the
// time since then isn't counted.
func (s *TimerService) StopAtMidnight() (timer.StopResult, error) { return s.m.StopAtMidnight() }
