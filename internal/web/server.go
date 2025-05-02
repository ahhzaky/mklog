package web

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/ahhzaky/mklog/internal/config"
	"github.com/ahhzaky/mklog/internal/utils"
)

// startWebServer starts a web server to display log contents
func StartWebServer() {
	// Parse web server specific flags
	webCmd := flag.NewFlagSet("webgraph", flag.ExitOnError)
	port := webCmd.String("port", config.WebPort, "Port to run the web server on")
	helpFlag := webCmd.Bool("help", false, "Show help for webgraph command")

	if err := webCmd.Parse(os.Args[2:]); err != nil {
		log.Fatalf("Failed to parse flags: %v", err)
	}

	// Check if help is requested
	if *helpFlag {
		fmt.Println("USAGE: mklog webgraph [OPTIONS]")
		webCmd.PrintDefaults()
		fmt.Println("\nEXAMPLES:")
		fmt.Println("  mklog webgraph")
		fmt.Println("  mklog webgraph -port 3000")
		return
	}

	// Check if log file exists
	if !utils.FileExists(config.LogFileName) {
		fmt.Printf("Error: Log file %s doesn't exist. Please run 'mklog init' first.\n", config.LogFileName)
		os.Exit(1)
	}

	// Set up HTTP server
	http.HandleFunc("/", HandleRoot)
	http.HandleFunc("/style.css", HandleCSS)
	http.HandleFunc("/refresh", HandleRefresh)

	fmt.Printf("Starting web server at http://localhost:%s\n", *port)
	fmt.Println("Press Ctrl+C to stop the server")
	if err := http.ListenAndServe(":"+*port, nil); err != nil {
		log.Fatalf("Failed to start web server: %v", err)
	}
}
