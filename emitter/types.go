package emitter

import "log"

type emitter[T any] struct {
	emitterChan chan T
	notClosed   bool
	emitterFunc func(T) error
	logger      *log.Logger
}
