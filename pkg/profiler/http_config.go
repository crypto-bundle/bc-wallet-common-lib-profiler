package profiler

import (
	"fmt"
	"time"
)

type ProfilerConfig struct {
	IsEnabled bool `envconfig:"PROFILER_ENABLED" default:"false"`

	Host         string        `envconfig:"PROFILER_HTTP_HOST" default:"0.0.0.0"`
	Port         uint16        `envconfig:"PROFILER_HTTP_PORT" default:"8087"`
	ReadTimeout  time.Duration `envconfig:"PROFILER_HTTP_READ_TIMEOUT" default:"5s"`
	WriteTimeout time.Duration `envconfig:"PROFILER_HTTP_WRITE_TIMEOUT" default:"10s"`

	IndexPath   string `envconfig:"PROFILER_HTTP_INDEX_PATH" default:"/debug/pprof/"`
	CmdLinePath string `envconfig:"PROFILER_HTTP_CMD_LINE_PATH" default:"/debug/pprof/cmdline"`
	ProfilePath string `envconfig:"PROFILER_HTTP_PROFILE_PATH" default:"/debug/pprof/profile"`
	SymbolPath  string `envconfig:"PROFILER_HTTP_SYMBOL_PATH" default:"/debug/pprof/symbol"`
	TracePath   string `envconfig:"PROFILER_HTTP_TRACE_PATH" default:"/debug/pprof/trace"`
}

func (c *ProfilerConfig) IsProfilerEnabled() bool {
	return c.IsEnabled
}

func (c *ProfilerConfig) GetProfilerHTTPListenAddress() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c *ProfilerConfig) GetProfilerHTTPReadTimeout() time.Duration {
	return c.ReadTimeout
}

func (c *ProfilerConfig) GetProfilerHTTPWriteTimeout() time.Duration {
	return c.WriteTimeout
}

func (c *ProfilerConfig) GetProfilerIndexPath() string {
	return c.IndexPath
}

func (c *ProfilerConfig) GetProfilerCmdLinePath() string {
	return c.CmdLinePath
}

func (c *ProfilerConfig) GetProfilerPath() string {
	return c.ProfilePath
}

func (c *ProfilerConfig) GetProfilerSymbolPath() string {
	return c.SymbolPath
}

func (c *ProfilerConfig) GetProfilerTracePath() string {
	return c.TracePath
}
