package worker

import (
	"context"
	"io"
	"log/slog"
	"testing"
)

func TestOutboxRelayStandbyWithoutDependencies(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	relay := NewOutboxRelay(nil, nil, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Tidak boleh panic atau blocking jika pool/Redis belum tersambung
	relay.Start(ctx)
}
