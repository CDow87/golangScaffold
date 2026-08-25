package platform

import (
	"runtime"
	"time"
)

func Name() string {
	return runtime.GOOS
}

func ReadHeaderTimeout() time.Duration {
	if runtime.GOOS == "windows" {
		return 10 * time.Second
	}

	return 5 * time.Second
}
