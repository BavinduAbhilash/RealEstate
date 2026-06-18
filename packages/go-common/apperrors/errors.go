package apperrors

type Error struct {
	Code    string
	Message string
	Details map[string]any
}

func (e Error) Error() string {
	return e.Message
}

func New(code string, message string) Error {
	return Error{Code: code, Message: message}
}

const (
	CodeValidation    = "VALIDATION_ERROR"
	CodeUnauthorized  = "UNAUTHORIZED"
	CodeForbidden     = "FORBIDDEN"
	CodeNotFound      = "NOT_FOUND"
	CodeConflict      = "CONFLICT"
	CodeInternal      = "INTERNAL_ERROR"
	CodeRateLimited   = "RATE_LIMITED"
	CodeIdempotency   = "IDEMPOTENCY_ERROR"
	CodeInvalidStatus = "INVALID_STATUS"
)
