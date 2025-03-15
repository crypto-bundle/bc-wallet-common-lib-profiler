# bc-wallet-common-lib-profiler

## Description

Library for manage profiler HTTP-server

Library contains:
* Config structs and implementation of wrapper http-server for standard golang profiler service

### Usage example
```go

import (
    commonLogger "github.com/crypto-bundle/bc-wallet-common-lib-logger/pkg/logger"
    commonProfiler "github.com/crypto-bundle/bc-wallet-common-lib-profiler/pkg/profiler"
)

func main() {
    var err error
    ctx, cancelCtxFunc := context.WithCancel(context.Background()) // root parent context with cancel
	
    loggerSrv, err := commonLogger.NewService(appCfg)
    if err != nil {
        log.Fatal(err.Error(), err)
    }
    loggerEntry := loggerSrv.NewLoggerEntry("main")

    err = profiler.Init(ctx)
    if err != nil {
        loggerEntry.Fatal("unable to init profiler", zap.Error(err))
    }
    loggerEntry.Info("profiler successfully initiated")
	
    err = profiler.ListenAndServe(ctx)
    if err != nil {
        loggerEntry.Fatal("unable to start profiler http server", zap.Error(err))
    }
    loggerEntry.Info("profiler successfully started")
	
}
```

## Contributors

* Author and maintainer - [@gudron (Alex V Kotelnikov)](https://github.com/gudron)

## Licence

**bc-wallet-common-lib-profiler** is licensed under the [MIT NON-AI](./LICENSE) License.