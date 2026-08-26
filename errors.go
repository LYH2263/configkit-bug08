package configkit

import "errors"

var (
	ErrClosed         = errors.New("configkit: kit closed")
	ErrEmptyLayers    = errors.New("configkit: empty layer set")
	ErrInvalidLayer   = errors.New("configkit: invalid layer")
	ErrPartialLoad    = errors.New("configkit: partial layer load")
	ErrSecretNotFound = errors.New("configkit: secret not found")
	ErrMergeFailed    = errors.New("configkit: merge failed")
	ErrWatchStopped   = errors.New("configkit: watch stopped")
)
