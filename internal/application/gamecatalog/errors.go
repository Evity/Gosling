package gamecatalog

import "errors"

var (
	ErrInvalidInput        = errors.New("invalid game catalog input")
	ErrLiveDisabled        = errors.New("live game sources are disabled")
	ErrSourceUnavailable   = errors.New("game source is unavailable")
	ErrCandidateNotFound   = errors.New("game candidate not found")
	ErrGameNotFound        = errors.New("catalog game not found")
	ErrJobNotFound         = errors.New("catalog sync job not found")
	ErrLinkConflict        = errors.New("external game identity is already linked")
	ErrRevisionConflict    = errors.New("catalog revision conflict")
	ErrIdempotencyConflict = errors.New("idempotency key was used with a different request")
	ErrSourceNotLinked     = errors.New("game has no confirmed link for this source")
)
