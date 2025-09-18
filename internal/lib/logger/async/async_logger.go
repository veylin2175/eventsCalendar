package async

import (
	"context"
	"log/slog"
	"sync"
)

func NewAsyncLogger(baseLogger *slog.Logger, bufferSize int) *slog.Logger {
	asyncHandler := NewAsyncHandler(baseLogger.Handler(), bufferSize)
	return slog.New(asyncHandler)
}

type AsyncHandler struct {
	handler slog.Handler
	logCh   chan slog.Record
	wg      sync.WaitGroup
}

func NewAsyncHandler(handler slog.Handler, bufferSize int) *AsyncHandler {
	ah := &AsyncHandler{
		handler: handler,
		logCh:   make(chan slog.Record, bufferSize),
	}

	ah.wg.Add(1)
	go ah.processLogs()

	return ah
}

func (ah *AsyncHandler) processLogs() {
	defer ah.wg.Done()

	for record := range ah.logCh {
		err := ah.handler.Handle(context.Background(), record)
		if err != nil {
			return
		}
	}
}

func (ah *AsyncHandler) Handle(ctx context.Context, r slog.Record) error {
	select {
	case ah.logCh <- r:
	default:
		err := ah.handler.Handle(ctx, r)
		if err != nil {
			return err
		}
	}
	return nil
}

func (ah *AsyncHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return NewAsyncHandler(ah.handler.WithAttrs(attrs), cap(ah.logCh))
}

func (ah *AsyncHandler) WithGroup(name string) slog.Handler {
	return NewAsyncHandler(ah.handler.WithGroup(name), cap(ah.logCh))
}

func (ah *AsyncHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return ah.handler.Enabled(ctx, level)
}

func (ah *AsyncHandler) Close() {
	close(ah.logCh)
	ah.wg.Wait()
}
