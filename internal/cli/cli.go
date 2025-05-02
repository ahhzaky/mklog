package cli

import (
	"fmt"
	"os"

	"github.com/ahhzaky/mklog/internal/log"
	"github.com/ahhzaky/mklog/internal/utils"
	"github.com/ahhzaky/mklog/internal/web"
)

func Run() {
	if len(os.Args) < 2 {
		utils.PrintHelp()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "init":
		log.InitLog()
	case "write":
		log.WriteLogEntry()
	case "webgraph":
		web.StartWebServer()
	case "help", "-h", "--help":
		utils.PrintHelp()
	case "-v", "--version", "version":
		utils.PrintVersion()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		fmt.Println("Run 'mklog help' for usage information")
		os.Exit(1)
	}
}
