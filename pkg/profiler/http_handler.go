package profiler

import (
	"context"
	"net/http"
	httpPprof "net/http/pprof"

	"go.uber.org/zap"
)

var nopHttpHandler = func(writer http.ResponseWriter, request *http.Request) {
	return
}

type httpProfilerHandler struct {
	cfgSvc     profilerConfigService
	muxHandler *http.ServeMux
	srv        *http.Server
}

func (h *httpProfilerHandler) Init(ctx context.Context) error {
	if !h.cfgSvc.IsProfilerEnabled() {
		return nil
	}

	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerIndexPath(), httpPprof.Index)
	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerCmdLinePath(), httpPprof.Cmdline)
	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerPath(), httpPprof.Profile)
	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerSymbolPath(), httpPprof.Symbol)
	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerTracePath(), httpPprof.Trace)

	return nil
}

func (h *httpProfilerHandler) ListenAndServe(ctx context.Context) error {
	if !h.cfgSvc.IsProfilerEnabled() {
		return nil
	}

	return h.srv.ListenAndServe()
}

func NewHTTPServer(logger *zap.Logger,
	cfg profilerConfigService,
) *httpProfilerHandler {
	muxHandler := http.NewServeMux()

	server := &http.Server{
		Addr:         cfg.GetProfilerHTTPListenAddress(),
		Handler:      muxHandler,
		ReadTimeout:  cfg.GetProfilerHTTPReadTimeout(),
		WriteTimeout: cfg.GetProfilerHTTPWriteTimeout(),
		ErrorLog:     zap.NewStdLog(logger),
	}

	return &httpProfilerHandler{
		srv:        server,
		muxHandler: muxHandler,
		cfgSvc:     cfg,
	}
}

func (h *httpProfilerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.muxHandler.ServeHTTP(w, r)

	return
}
