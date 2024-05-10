package profiler

import (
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
