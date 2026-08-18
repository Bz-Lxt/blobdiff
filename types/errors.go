package types

import "errors"

// Sentinel errors returned by the public engine API. HTTP handlers map these to
// status codes; tests assert on the identity of the error value, so callers
// must compare with == rather than errors.Is when matching the sentinels.
var (
	ErrNotFound  = errors.New("blob not found")
	ErrInvalid   = errors.New("invalid blob")
	ErrConflict  = errors.New("blob conflict")
	ErrCanceled  = errors.New("operation canceled")
	ErrQuota     = errors.New("quota exhausted")
	ErrIntegrity = errors.New("integrity check failed")
)

// Classify returns the stable category name for an error, used by the ops page
// and the event log so that future error variants can be grouped without
// callers depending on concrete sentinel identity.
func Classify(err error) string {
	switch err {
	case ErrNotFound:
		return "not_found"
	case ErrInvalid:
		return "invalid"
	case ErrConflict:
		return "conflict"
	case ErrCanceled:
		return "canceled"
	case ErrQuota:
		return "quota"
	case ErrIntegrity:
		return "integrity"
	case nil:
		return "ok"
	default:
		return "internal"
	}
}

// IsRetryable reports whether an error of this class is worth retrying.
func IsRetryable(err error) bool {
	switch err {
	case ErrQuota, ErrCanceled:
		return true
	default:
		return false
	}
}
