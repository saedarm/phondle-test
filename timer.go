package main

import "time"

type Timer struct {
	duration time.Duration
	start    time.Time
}

func NewTimer(d time.Duration) *Timer {
	return &Timer{duration: d, start: time.Now()}
}

func (t *Timer) Update() {
	// nothing needed per-frame
}

func (t *Timer) Reset() {
	t.start = time.Now()
}

func (t *Timer) Remaining() time.Duration {
	elapsed := time.Since(t.start)
	if elapsed >= t.duration {
		return 0
	}
	return t.duration - elapsed
}

func (t *Timer) IsExpired() bool {
	return time.Since(t.start) >= t.duration
}
