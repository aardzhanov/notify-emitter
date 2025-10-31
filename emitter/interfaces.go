package emitter

import (
	"context"
	"log"
)

type Emitter[T any] interface {
	Push(msg T) error
	EmmiterWork(ctx context.Context)
}

func NewEmitter[T any](fu func(T) error, logger *log.Logger) Emitter[T] {
	return &emitter[T]{
		emitterChan: make(chan T),
		notClosed:   true,
		emitterFunc: fu,
		logger:      logger,
	}
}
