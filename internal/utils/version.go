package utils

import (
	"fmt"
	"runtime"
	"time"

	"github.com/ahhzaky/mklog/internal/config"
)

// print version displays the version information
func PrintVersion() {
	fmt.Printf("Mklog version %s\n", config.Version)
	fmt.Printf("Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Go Version: %s\n", runtime.Version())
	fmt.Printf("Build Date: %s\n", time.Now().Format(config.DateTimeFormat))
	fmt.Printf("Documentation: https://github.com/ahhzaky/mklog \n")
}
