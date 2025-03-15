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
