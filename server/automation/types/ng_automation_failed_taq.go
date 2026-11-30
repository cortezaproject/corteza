package types

import (
	"github.com/crusttech/human/server/pkg/errors"
)

type (
	// FailedTAQ is the TAQ a triggered run that failed an event belongs to
	FailedTAQ struct {
		ID   uint64
		Name string
	}

	// failedTAQKey is the error meta key of a FailedTAQ; a non-string key keeps
	// it out of API responses
	failedTAQKey struct{}
)

// WithFailedTAQ names TAQ a on err, so whoever logs the error can say which
// TAQ failed; a plain error is wrapped in an *errors.Error first
func WithFailedTAQ(err error, a *NgAutomation) error {
	if err == nil {
		return nil
	}

	e, ok := err.(*errors.Error)
	if !ok {
		e = errors.New(errors.KindInternal, err.Error(), errors.Wrap(err))
	}

	taq := FailedTAQ{ID: a.ID, Name: a.Handle}
	if a.Meta != nil && a.Meta.Short != "" {
		taq.Name = a.Meta.Short
	}

	return e.Apply(errors.Meta(failedTAQKey{}, taq))
}

// FailedTAQOf returns the TAQ named on err, if any
func FailedTAQOf(err error) (FailedTAQ, bool) {
	var e *errors.Error
	if !errors.As(err, &e) {
		return FailedTAQ{}, false
	}

	v, ok := e.MetaValue(failedTAQKey{})
	if !ok {
		return FailedTAQ{}, false
	}

	taq, ok := v.(FailedTAQ)
	return taq, ok
}
