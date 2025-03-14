package profiler

import (
	"log"
	"log/slog"
	"time"
)

type profilerConfigService interface {
	IsProfilerEnabled() bool

	GetProfilerHTTPListenAddress() string
	GetProfilerHTTPReadTimeout() time.Duration
	GetProfilerHTTPWriteTimeout() time.Duration

	GetProfilerIndexPath() string
	GetProfilerCmdLinePath() string
	GetProfilerPath() string
	GetProfilerSymbolPath() string
	GetProfilerTracePath() string
}

type loggerBuilderService interface {
	NewStdNamedLoggerEntry(named string, fields ...any) *log.Logger

	NewSlogNamedLoggerEntry(named string, fields ...any) *slog.Logger
}

//nolint:interfacebloat //it's ok here, we need it we must use it as one big interface
type errorFormatterService interface {
	ErrWithCode(err error, code int) error
	NewErrorWithCode(text string, code int) error
	ErrorGetCode(err error) int
	ErrGetCode(err error) int
	ErrorCodeIsOneOf(err error, codes ...int) (int, bool)
	ErrCodeIsOneOf(err error, codes ...int) (int, bool)
	// ErrorNoWrap function for pseudo-wrap error, must be used in case of linter warnings...
	ErrorNoWrap(err error) error
	// ErrNoWrap same with ErrorNoWrap function, just alias for ErrorNoWrap, just short function name...
	ErrNoWrap(err error) error
	ErrorOnly(err error, details ...string) error
	Error(err error, details ...string) error
	Errorf(err error, format string, args ...interface{}) error
	NewError(details ...string) error
	NewErrorf(format string, args ...interface{}) error
}
