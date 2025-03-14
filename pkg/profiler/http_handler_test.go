package profiler

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"testing"
)

var _ errorFormatterService = (*errFmt)(nil)

var ErrMockFormatter = errors.New("mock_err_formatter")

type loggerBuilder struct {
}

func (l *loggerBuilder) NewStdNamedLoggerEntry(named string, fields ...any) *log.Logger {
	return log.Default()
}

func (l *loggerBuilder) NewSlogNamedLoggerEntry(named string, fields ...any) *slog.Logger {
	return slog.Default()
}

func NewMockLoggerBuilder() *loggerBuilder {
	return &loggerBuilder{}
}

type errFmt struct {
}

func (f *errFmt) NewErrorWithCode(text string, code int) error {
	return ErrMockFormatter
}

func (f *errFmt) ErrorCodeIsOneOf(err error, codes ...int) (int, bool) {
	return -1, false
}

func (f *errFmt) ErrCodeIsOneOf(err error, codes ...int) (int, bool) {
	return -1, false
}

func (f *errFmt) ErrorWithCode(_ error, _ int) error {
	return ErrMockFormatter
}

func (f *errFmt) ErrWithCode(_ error, _ int) error {
	return ErrMockFormatter
}

func (f *errFmt) ErrorGetCode(_ error) int {
	return -1
}

func (f *errFmt) ErrGetCode(_ error) int {
	return -1
}

func (f *errFmt) ErrorNoWrap(_ error) error {
	return ErrMockFormatter
}

func (f *errFmt) ErrNoWrap(_ error) error {
	return ErrMockFormatter
}

func (f *errFmt) ErrorOnly(_ error, _ ...string) error {
	return ErrMockFormatter
}

func (f *errFmt) Error(_ error, _ ...string) error {
	return ErrMockFormatter
}

func (f *errFmt) Errorf(_ error, _ string, _ ...interface{}) error {
	return ErrMockFormatter
}

func (f *errFmt) NewError(_ ...string) error {
	return ErrMockFormatter
}

func (f *errFmt) NewErrorf(_ string, _ ...interface{}) error {
	return ErrMockFormatter
}

func NewMockErrFormatter() *errFmt {
	return &errFmt{}
}

func TestNewHTTPServer(t *testing.T) {
	var err error
	ctx, cancelCtxFunc := context.WithCancel(context.Background()) // root parent context with cancel

	profilerSvc := NewHTTPServer(NewMockLoggerBuilder(), NewMockErrFormatter(), &ProfilerConfig{
		IsEnabled:    true,
		Host:         "localhost",
		Port:         8081,
		ReadTimeout:  0,
		WriteTimeout: 0,
		IndexPath:    "/debug/pprof/",
		CmdLinePath:  "/debug/pprof/cmdline",
		ProfilePath:  "/debug/pprof/profile",
		SymbolPath:   "/debug/pprof/symbol",
		TracePath:    "/debug/pprof/trace",
	})

	err = profilerSvc.Init(ctx)
	if err != nil {
		t.Fatalf("unable to init profiler service")
	}

	err = profilerSvc.ListenAndServe(ctx)
	if err != nil {
		t.Fatalf("unable to start profiler ")
	}

	cancelCtxFunc()

}
