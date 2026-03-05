package cluster

import (
	"log/slog"
	"os"
)

func init() {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelWarn,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)

	MessageRepo.Register(&testStringMessage{})
	MessageRepo.Register(&testIntMessage{})
}
