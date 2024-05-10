package profiler

import (
	"context"
	"errors"
	"net"
	"net/http"
	httpPprof "net/http/pprof"

	"go.uber.org/zap"
)

var nopHttpHandler = func(writer http.ResponseWriter, request *http.Request) {
	return
}

type httpProfilerHandler struct {
	logger *zap.Logger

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

	ln, err := net.Listen("tcp", h.srv.Addr)
	if err != nil {
		h.logger.Error("unable to listen by address",
			zap.Error(err))

		return err
	}

	go h.serve(ctx, ln)

	return nil
}

func (h *httpProfilerHandler) serve(ctx context.Context, ln net.Listener) {
	newCtx, causeFunc := context.WithCancelCause(ctx)
	go func() {
		intErr := h.srv.Serve(ln)
		if intErr != nil {
			h.logger.Error("unable to start http server",
				zap.Error(intErr))

			causeFunc(intErr)
		}
	}()

	select {
	case <-newCtx.Done():
		intErr := newCtx.Err()
		if !errors.Is(intErr, context.Canceled) {
			h.logger.Error("ctx cause errors", zap.Error(intErr))

			return
		}

		intErr = h.srv.Shutdown(ctx)
		if intErr != nil {
			h.logger.Error("unable to graceful shutdown http server", zap.Error(intErr))
		}

		return
	}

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

	// let's disable standard pprof handlers
	http.DefaultServeMux = &http.ServeMux{}
	http.HandleFunc("/debug/pprof/", nopHttpHandler)
	http.HandleFunc("/debug/pprof/cmdline", nopHttpHandler)
	http.HandleFunc("/debug/pprof/profile", nopHttpHandler)
	http.HandleFunc("/debug/pprof/symbol", nopHttpHandler)
	http.HandleFunc("/debug/pprof/trace", nopHttpHandler)

	return &httpProfilerHandler{
		logger:     logger,
		srv:        server,
		muxHandler: muxHandler,
		cfgSvc:     cfg,
	}
}

func (h *httpProfilerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.muxHandler.ServeHTTP(w, r)

	return
}
