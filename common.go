package glsp

import (
	contextpkg "context"
	"encoding/json"
)

type LspProtocolVersion int

const (
	Protocol_3_16 LspProtocolVersion = iota
	Protocol_3_17
	Protocol_3_18
)

type NotifyFunc func(method string, params any)
type CallFunc func(method string, params any, result any)

type Context struct {
	Method           string
	Params           json.RawMessage
	Notify           NotifyFunc
	Call             CallFunc
	Context          contextpkg.Context // can be nil
	Protocol_Version LspProtocolVersion
}

type RPCHandler interface {
	// Handle(context *Context) (result any, validMethod bool, validParams bool, err error)
	IsInitialized() bool
	SetInitialized(initialized bool)
	GetVersion() LspProtocolVersion
	GetMethodMap() map[string]HandlerInterface
}

type HandlerInterface interface {
	Handle(*Context, []byte) (any, error)
}

type HandlerFunc[P, R any] func(*Context, *P) (R, error)

// Implement the HandlerInterface
func (h HandlerFunc[P, R]) Handle(ctx *Context, params []byte) (any, error) {
	var p P
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	result, err := h(ctx, &p)
	if err != nil {
		return nil, err
	}

	// Handle the case where R is struct{} (void return)
	var zero R
	if any(zero) == any(struct{}{}) {
		return nil, nil
	}

	return result, nil
}

// Factory function for notification handlers (return only error)
func NewNotificationHandler[P any](fn func(*Context, *P) error) HandlerInterface {
	return HandlerFunc[P, struct{}](func(ctx *Context, p *P) (struct{}, error) {
		return struct{}{}, fn(ctx, p)
	})
}

// Factory function for context-only handlers (no parameters)
func NewContextOnlyHandler(fn func(*Context) error) HandlerInterface {
	return HandlerFunc[struct{}, struct{}](func(ctx *Context, _ *struct{}) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
}

// Factory function for handlers with specific return types - converts to any
func NewTypedHandler[P, R any](fn func(*Context, *P) (R, error)) HandlerInterface {
	return HandlerFunc[P, any](func(ctx *Context, p *P) (any, error) {
		result, err := fn(ctx, p)
		if err != nil {
			return nil, err
		}
		return result, nil
	})
}
