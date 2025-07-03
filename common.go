package glsp

import (
	contextpkg "context"
	"encoding/json"
)

type LspProtocolVersion int

const (
	Protocol_3_16 LspProtocolVersion = iota
	Protocol_3_17
)

type NotifyFunc func(method string, params any)
type CallFunc func(method string, params any, result any)

type Context struct {
	Method  string
	Params  json.RawMessage
	Notify  NotifyFunc
	Call    CallFunc
	Context contextpkg.Context // can be nil
}

type RPCHandler interface {
	Handle(context *Context) (result any, validMethod bool, validParams bool, err error)
	IsInitialized() bool
	SetInitialized(initialized bool)
	GetVersion() LspProtocolVersion
}
