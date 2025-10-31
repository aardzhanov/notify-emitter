package emitter

import (
	"context"
	"errors"
)

func (e *emitter[T]) log(message string) {
	if e.logger != nil {
		e.logger.Println(message)
	}
}

func (e *emitter[T]) close() {
	if e.notClosed {
		close(e.emitterChan)
		e.notClosed = false
		return
	}
	e.log("channel already closed")
}

func (e *emitter[T]) Push(msg T) error {
	if e.notClosed {
		e.emitterChan <- msg
		return nil
	}
	return errors.New("can not write to closed channel")
}

func (e *emitter[T]) EmmiterWork(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				e.close()
				e.log("timeout")
				return
			case msg, ok := <-e.emitterChan:
				if !ok {
					e.log("channel closed")
					return
				}
				if err := e.emitterFunc(msg); err != nil {
					e.log(err.Error())
				}
			}
		}
	}()
}
