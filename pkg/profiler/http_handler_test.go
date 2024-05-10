package profiler

import (
	"context"
	"go.uber.org/zap/zaptest"
	"testing"
)

func TestNewHTTPServer(t *testing.T) {
	var err error
	ctx, cancelCtxFunc := context.WithCancel(context.Background()) // root parent context with cancel

	logger := zaptest.NewLogger(t)

	profilerSvc := NewHTTPServer(logger, &ProfilerConfig{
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
