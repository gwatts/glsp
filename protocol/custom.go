package protocol

import (
	"github.com/tliron/glsp"

	"github.com/tliron/glsp/protocol/translation"
)

type CustomMethodRequest[P any, R any] func(context *glsp.Context, params *P) (R, error)
type CustomMethodNotification[P any] func(context *glsp.Context, params *P) error

var customMethods = make(map[string]glsp.HandlerInterface)

func (h *Handler_316) GetCustomMethods() map[string]glsp.HandlerInterface {
	return customMethods
}

func (h *Handler_317) GetCustomMethods() map[string]glsp.HandlerInterface {
	return customMethods
}

func AddCustomRequest[P any, R any](method string, handler CustomMethodRequest[P, R]) {
	customMethods[method] = translation.NewTypedHandler(handler)
}

func AddCustomNotification[P any](method string, handler CustomMethodNotification[P]) {
	customMethods[method] = translation.NewNotificationHandler(handler)
}
