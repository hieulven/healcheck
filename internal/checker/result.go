package checker

import "time"

type Status string

const (
	StatusUp      Status = "UP"
	StatusDown    Status = "DOWN"
	StatusInvalid Status = "INVALID"
)

type Result struct {
	URL        string
	Status     Status
	StatusCode int
	Duration   time.Duration
	Error      string
}
