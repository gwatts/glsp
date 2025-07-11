package protocol

import (
	"github.com/tliron/glsp"
)

// https://microsoft.github.io/language-server-protocol/specifications/specification-3-16#cancelRequest

type CancelParams struct {
	/**
	 * The request id to cancel.
	 */
	ID IntegerOrString `json:"id"`
}

// https://microsoft.github.io/language-server-protocol/specifications/specification-3-16#progress

type RequestFunc[P any, R any] func(context *glsp.Context, params *P) (R, error)
type NotificationFunc[P any] func(context *glsp.Context, params *P) error
type ContextOnlyFunc func(context *glsp.Context) error

type ProgressParams struct {
	/**
	 * The progress token provided by the client or server.
	 */
	Token ProgressToken `json:"token"`

	/**
	 * The progress data.
	 */
	Value any `json:"value"`
}

type ProgressToken = IntegerOrString
