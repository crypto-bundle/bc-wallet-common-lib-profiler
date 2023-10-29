package profiler

import (
	"time"
)

type profilerConfigService interface {
	IsProfilerEnabled() bool

	GetHTTPListenAddress() string
	GetHTTPHandlerPath() string
	GetHTTPReadTimeout() time.Duration
	GetHTTPWriteTimeout() time.Duration

	GetProfilerIndexPath() string
	GetProfilerCmdLinePath() string
	GetProfilerPath() string
	GetProfilerSymbolPath() string
	GetProfilerTracePath() string
}
