package utils

import (
	"fmt"

	"github.com/ahhzaky/mklog/internal/config"
)

// printHelp displays the help information
func PrintHelp() {
	helpText := `
MKLOG - Project Log Management Tool
Version: ` + config.Version + `
A simple tool to manage project logs with a web interface for visualization.

USAGE:
  mklog COMMAND [OPTIONS]

COMMANDS:
  init       Initialize a new log file (LOGPROJECT.log)
  write      Add a new entry to the log file
  webgraph   Start a web server to visualize log entries
  help       Display this help information
  version    Display version information

WRITE COMMAND OPTIONS:
  -c         Comment for the log entry (required)
  -d         Description for the log entry (optional, default: "Description Default")
  -sA        Set status to "Approve" (default if no status flag is provided)
  -sR        Set status to "Reject"
  -sP        Set status to "Prepare"

EXAMPLES:
  # Initialize a new log file
  mklog init

  # Add a log entry with required comment only (defaults to Approve status)
  mklog write -c "Initial code implementation"

  # Add a log entry with comment and description
  mklog write -c "Fixed login bug" -d "Resolved issue with user authentication timeout"

  # Add a log entry with Reject status
  mklog write -c "UI design proposal" -d "Color scheme needs revision" -sR

  # Start web visualization server
  mklog webgraph

NOTES:
  - You must run 'mklog init' before using other commands if LOGPROJECT.log doesn't exist
  - The web server runs on http://localhost:8080
  - Each log entry is automatically timestamped when added
  - If no status flag is provided, "Approve" is used as default

For more information or support, contact your project administrator. Thank you! 
Created by: https://github.com/ahhzaky
`
	fmt.Println(helpText)
}
