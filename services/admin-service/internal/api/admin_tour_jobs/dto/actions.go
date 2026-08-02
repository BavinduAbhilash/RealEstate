package dto

type Action string

const (
	ActionRetry  Action = "retry"
	ActionCancel Action = "cancel"
)
