package server

import (
	"strings"

	"github.com/tliron/commonlog"
)

type JSONRPCLogger struct {
	log commonlog.Logger
}

// ([jsonrpc2.Logger] interface)
func (s *JSONRPCLogger) Printf(format string, v ...any) {
	s.log.Debugf(strings.TrimSuffix(format, "\n"), v...)
}
