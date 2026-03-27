package scheduler

import (
	"errors"
	"regexp"
)

var jobIDPattern = regexp.MustCompile(`^J-[A-Za-z0-9\-]+-\d+$`)

// ValidateJobID checks if a job ID matches the expected pattern
func ValidateJobID(id string) error {
	if !jobIDPattern.MatchString(id) {
		return errors.New("invalid job ID format")
	}
	return nil
}
