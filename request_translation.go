package glsp

import "encoding/json"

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

// Factory function for handlers with non-specific return types - converts to any
func NewCustomHandler(fn func(ctx *Context, p json.RawMessage) (any, error)) HandlerInterface {
	return HandlerFunc[json.RawMessage, any](func(ctx *Context, p *json.RawMessage) (any, error) {
		result, err := fn(ctx, *p)
		if err != nil {
			return nil, err
		}
		return result, nil
	})
}
