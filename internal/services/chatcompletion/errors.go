package chatcompletion

// PublicError is a validation or configuration failure whose message is
// safe and actionable for API clients. The service only returns errors of
// this type; internal causes are logged inside the service and never
// exposed.
type PublicError struct {
	Message string
}

func (e *PublicError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func publicError(message string) *PublicError {
	return &PublicError{Message: message}
}
