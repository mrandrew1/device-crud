package service

import "errors"

var (
	ErrStoreNotFound = errors.New("store: not found")
	ErrStoreConflict = errors.New("store: conflict")
	ErrStoreBadInput = errors.New("store: bad input")
)

func mapStoreErr(err error) error {
	switch {
	case errors.Is(err, ErrStoreNotFound):
		return ErrNotFound
	case errors.Is(err, ErrStoreConflict):
		return ErrConflict
	case errors.Is(err, ErrStoreBadInput):
		return ErrValidation
	default:
		return err
	}
}

