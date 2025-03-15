/*
 *
 *
 * MIT NON-AI License
 *
 * Copyright (c) 2022-2025 Aleksei Kotelnikov(gudron2s@gmail.com)
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy of the software and associated documentation files (the "Software"),
 * to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense,
 * and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions.
 *
 * The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.
 *
 * In addition, the following restrictions apply:
 *
 * 1. The Software and any modifications made to it may not be used for the purpose of training or improving machine learning algorithms,
 * including but not limited to artificial intelligence, natural language processing, or data mining. This condition applies to any derivatives,
 * modifications, or updates based on the Software code. Any usage of the Software in an AI-training dataset is considered a breach of this License.
 *
 * 2. The Software may not be included in any dataset used for training or improving machine learning algorithms,
 * including but not limited to artificial intelligence, natural language processing, or data mining.
 *
 * 3. Any person or organization found to be in violation of these restrictions will be subject to legal action and may be held liable
 * for any damages resulting from such use.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM,
 * DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE
 * OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
 *
 */

package profiler

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/pprof"
)

//nolint:gochecknoglobals // it's ok here, we need it
var nopHTTPHandler = func(writer http.ResponseWriter, request *http.Request) {}

type httpProfilerHandler struct {
	l *slog.Logger
	e errorFormatterService

	cfgSvc     profilerConfigService
	muxHandler *http.ServeMux
	srv        *http.Server
}

func (h *httpProfilerHandler) Init(ctx context.Context) error {
	if !h.cfgSvc.IsProfilerEnabled() {
		return nil
	}

	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerIndexPath(), pprof.Index)
	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerCmdLinePath(), pprof.Cmdline)
	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerPath(), pprof.Profile)
	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerSymbolPath(), pprof.Symbol)
	h.muxHandler.HandleFunc(h.cfgSvc.GetProfilerTracePath(), pprof.Trace)

	return nil
}

func (h *httpProfilerHandler) ListenAndServe(ctx context.Context) error {
	if !h.cfgSvc.IsProfilerEnabled() {
		return nil
	}

	listenTCP, err := net.Listen("tcp", h.srv.Addr)
	if err != nil {
		h.l.Error("unable to listen by address",
			slog.Any("error", err))

		return h.e.ErrorOnly(err)
	}

	go h.serve(ctx, listenTCP)

	return nil
}

func (h *httpProfilerHandler) serve(ctx context.Context, ln net.Listener) {
	newCtx, causeFunc := context.WithCancelCause(ctx)

	go func() {
		intErr := h.srv.Serve(ln)
		if intErr != nil {
			h.l.Error("unable to start http server", slog.Any("error", intErr))

			causeFunc(intErr)
		}
	}()

	<-newCtx.Done()

	intErr := newCtx.Err()

	if !errors.Is(intErr, context.Canceled) {
		h.l.Error("ctx cause errors", slog.Any("error", intErr))

		return
	}

	intErr = h.srv.Shutdown(ctx)
	if intErr != nil {
		h.l.Error("unable to graceful shutdown http server", slog.Any("error", intErr))
	}
}

func NewHTTPServer(loggerBuilderSvc loggerBuilderService,
	errFmtSvc errorFormatterService,
	cfg profilerConfigService,
) *httpProfilerHandler {
	muxHandler := http.NewServeMux()

	server := &http.Server{
		Addr:                         cfg.GetProfilerHTTPListenAddress(),
		Handler:                      muxHandler,
		DisableGeneralOptionsHandler: false,
		TLSConfig:                    nil,
		ReadTimeout:                  cfg.GetProfilerHTTPReadTimeout(),
		ReadHeaderTimeout:            0,
		WriteTimeout:                 cfg.GetProfilerHTTPWriteTimeout(),
		IdleTimeout:                  0,
		MaxHeaderBytes:               0,
		TLSNextProto:                 nil,
		ConnState:                    nil,
		ErrorLog:                     loggerBuilderSvc.NewStdNamedLoggerEntry("profiler_err"),
		BaseContext:                  nil,
		ConnContext:                  nil,
	}

	// let's disable standard pprof handlers
	http.DefaultServeMux = &http.ServeMux{}
	http.HandleFunc("/debug/pprof/", nopHTTPHandler)
	http.HandleFunc("/debug/pprof/cmdline", nopHTTPHandler)
	http.HandleFunc("/debug/pprof/profile", nopHTTPHandler)
	http.HandleFunc("/debug/pprof/symbol", nopHTTPHandler)
	http.HandleFunc("/debug/pprof/trace", nopHTTPHandler)

	return &httpProfilerHandler{
		l:          loggerBuilderSvc.NewSlogNamedLoggerEntry("profiler"),
		e:          errFmtSvc,
		srv:        server,
		muxHandler: muxHandler,
		cfgSvc:     cfg,
	}
}

func (h *httpProfilerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.muxHandler.ServeHTTP(w, r)
}
