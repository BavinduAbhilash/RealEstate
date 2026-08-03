package process_notifications

import "context"

// ProcessNotificationsLogic is the independently composable logic layer for the process_notifications API.
type Processor interface{ ProcessOnce(context.Context) error }

type ProcessNotificationsLogic struct{ processor Processor }

func NewProcessNotificationsLogic(processor Processor) *ProcessNotificationsLogic {
	return &ProcessNotificationsLogic{processor: processor}
}

func (logic *ProcessNotificationsLogic) ProcessOnce(ctx context.Context) error {
	return logic.processor.ProcessOnce(ctx)
}
