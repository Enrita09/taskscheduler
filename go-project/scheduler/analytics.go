package scheduler

import (
	"math"
	"sort"
)

type JobAnalytics struct {
	Durations []float64 // in seconds
}

func NewJobAnalytics(jobs []*Job) *JobAnalytics {
	durations := make([]float64, 0, len(jobs))
	for _, job := range jobs {
		if job.StartedAt != nil && job.CompletedAt != nil {
			d := job.CompletedAt.Sub(*job.StartedAt).Seconds()
			durations = append(durations, d)
		}
	}
	return &JobAnalytics{Durations: durations}
}

func (a *JobAnalytics) Mean() float64 {
	if len(a.Durations) == 0 {
		return 0
	}
	sum := 0.0
	for _, d := range a.Durations {
		sum += d
	}
	return sum / float64(len(a.Durations))
}

func (a *JobAnalytics) Median() float64 {
	n := len(a.Durations)
	if n == 0 {
		return 0
	}
	ds := append([]float64(nil), a.Durations...)
	sort.Float64s(ds)
	mid := n / 2
	if n%2 == 0 {
		return (ds[mid-1] + ds[mid]) / 2
	}
	return ds[mid]
}

func (a *JobAnalytics) StdDev() float64 {
	mean := a.Mean()
	var sum float64
	for _, d := range a.Durations {
		diff := d - mean
		sum += diff * diff
	}
	return math.Sqrt(sum / float64(len(a.Durations)))
}
