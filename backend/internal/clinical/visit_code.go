package clinical

import (
	"errors"
	"strings"
	"time"
)

var ErrNoVisitCode = errors.New("no approved visit code for this date")

// PostpartumVisitCode derives KF/KN codes from the birth timestamp and visit
// timestamp using the interval draft in SKILLS.md. The interval endpoints are
// inclusive. Visits in the gaps between intervals intentionally receive no
// code and must not be force-mapped by the caller.
func PostpartumVisitCode(episodeType string, birthAt, visitAt time.Time) (string, error) {
	if birthAt.IsZero() || visitAt.IsZero() || visitAt.Before(birthAt) {
		return "", ErrNoVisitCode
	}
	elapsed := visitAt.Sub(birthAt)
	if elapsed < 6*time.Hour {
		return "", ErrNoVisitCode
	}
	typeCode := strings.ToUpper(strings.TrimSpace(episodeType))
	switch typeCode {
	case "PNC":
		return intervalCode(elapsed, []time.Duration{48 * time.Hour, 7 * 24 * time.Hour, 28 * 24 * time.Hour, 42 * 24 * time.Hour}, []string{"KF1", "KF2", "KF3", "KF4"})
	case "NEONATAL":
		return intervalCode(elapsed, []time.Duration{48 * time.Hour, 7 * 24 * time.Hour, 28 * 24 * time.Hour}, []string{"KN1", "KN2", "KN3"})
	default:
		return "", ErrNoVisitCode
	}
}

func intervalCode(elapsed time.Duration, ends []time.Duration, codes []string) (string, error) {
	starts := []time.Duration{6 * time.Hour, 72 * time.Hour, 8 * 24 * time.Hour, 29 * 24 * time.Hour}
	for i, end := range ends {
		if elapsed >= starts[i] && elapsed <= end {
			return codes[i], nil
		}
	}
	return "", ErrNoVisitCode
}
