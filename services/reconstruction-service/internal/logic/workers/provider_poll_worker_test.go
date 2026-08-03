package workers

import (
	"context"
	"testing"
)

type fakePendingProcessor struct {
	calls     int
	lastLimit int
}

func (f *fakePendingProcessor) ProcessPending(_ context.Context, limit int) error {
	f.calls++
	f.lastLimit = limit
	return nil
}

func TestProviderPollWorkerProcessesBatch(t *testing.T) {
	t.Parallel()
	processor := &fakePendingProcessor{}
	worker := NewProviderPollWorker(processor, 0, 7)
	if err := worker.ProcessOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if processor.calls != 1 {
		t.Fatalf("calls = %d", processor.calls)
	}
	if processor.lastLimit != 7 {
		t.Fatalf("batch limit = %d", processor.lastLimit)
	}
}
