package log

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ahhzaky/mklog/internal/config"
	"github.com/ahhzaky/mklog/internal/utils"
)

// initLog initializes a new log file if it doesn't exist
func InitLog() {
	// Check if log file already exists
	if utils.FileExists(config.LogFileName) {
		fmt.Printf("Log file %s already exists\n", config.LogFileName)
		return
	}

	file, err := os.Create(config.LogFileName)
	if err != nil {
		log.Fatalf("Failed to create log file: %v", err)
	}
	defer file.Close()

	// Write header to the log file
	_, err = file.WriteString("File Log manager\n")
	if err != nil {
		log.Fatalf("Failed to write to log file: %v", err)
	}

	fmt.Printf("Log file %s created successfully\n", config.LogFileName)
}

func WriteLogEntry() {
	// Create a new FlagSet for the write command
	writeCmd := flag.NewFlagSet("write", flag.ExitOnError)

	// Define flags for the write command
	comment := writeCmd.String("c", "", "Comment for the log entry (required)")
	description := writeCmd.String("d", config.DefaultDescription, "Description for the log entry")
	statusApprove := writeCmd.Bool("sA", false, "Set status to Approve")
	statusReject := writeCmd.Bool("sR", false, "Set status to Reject")
	statusPrepare := writeCmd.Bool("sP", false, "Set status to Prepare")

	// Add help flag
	helpFlag := writeCmd.Bool("help", false, "Show help for write command")

	// Parse the flags after the "write" command
	if err := writeCmd.Parse(os.Args[2:]); err != nil {
		log.Fatalf("Failed to parse flags: %v", err)
	}

	// Check if help is requested
	if *helpFlag {
		fmt.Println("USAGE: mklog write [OPTIONS]")
		writeCmd.PrintDefaults()
		fmt.Println("\nEXAMPLES:")
		fmt.Println("  mklog write -c \"Initial implementation\" -d \"First version of the feature\" -sA")
		fmt.Println("  mklog write -c \"Bug fix\" -d \"Fixed crash on startup\"")
		fmt.Println("  mklog write -c \"UI review\" -d \"Design needs revision\" -sR")
		return
	}

	// Check for required comment
	if *comment == "" {
		fmt.Println("Error: Comment (-c) is required")
		fmt.Println("Run 'mklog write -help' for usage information")
		os.Exit(1)
	}

	// Check if log file exists
	if !utils.FileExists(config.LogFileName) {
		fmt.Printf("Error: Log file %s doesn't exist. Please run 'mklog init' first.\n", config.LogFileName)
		os.Exit(1)
	}

	// Determine status
	var status string
	switch {
	case *statusReject:
		status = "Reject"
	case *statusPrepare:
		status = "Prepare"
	case *statusApprove:
		status = "Approve"
	default:
		// Default to Approve if no status flag is provided
		status = "Approve"
	}

	// Format current time
	timestamp := time.Now().Format(config.DateTimeFormat)

	// Create log entry line
	logLine := fmt.Sprintf("[%s] [%s] [\"%s\"] [\"%s\"]\n",
		timestamp, status, *comment, *description)

	// Append to log file
	file, err := os.OpenFile(config.LogFileName, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer file.Close()

	if _, err := file.WriteString(logLine); err != nil {
		log.Fatalf("Failed to write to log file: %v", err)
	}

	fmt.Printf("Log entry added successfully with status: %s\n", status)
}
