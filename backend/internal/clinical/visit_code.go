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
	typeCode := strings.ToUpper(strings.TrimSpace(episodeType))
	dayAge := int(localCalendarDay(visitAt).Sub(localCalendarDay(birthAt)).Hours() / 24)
	switch typeCode {
	case "PNC":
		switch {
		case elapsed >= 6*time.Hour && elapsed <= 48*time.Hour && dayAge <= 2:
			return "KF1", nil
		case dayAge >= 3 && dayAge <= 7:
			return "KF2", nil
		case dayAge >= 8 && dayAge <= 28:
			return "KF3", nil
		case dayAge >= 29 && dayAge <= 42:
			return "KF4", nil
		default:
			return "", ErrNoVisitCode
		}
	case "NEONATAL":
		switch {
		case elapsed >= 6*time.Hour && elapsed <= 48*time.Hour:
			return "KN1", nil
		case dayAge >= 3 && dayAge <= 7:
			return "KN2", nil
		case dayAge >= 8 && dayAge <= 28:
			return "KN3", nil
		default:
			return "", ErrNoVisitCode
		}
	default:
		return "", ErrNoVisitCode
	}
}
