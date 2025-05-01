package main

import (
	"bufio"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	// LogFileName is the name of the log file, costume file name
	LogFileName = "LOGPROJECT.log"
	// DateTimeFormat is the format for date and time in logs
	DateTimeFormat = "2006-01-02 15:04:05.000"
	// DefaultDescription is the default description if none provided
	DefaultDescription = "Description Default"
	// WebPort is the port for the web server
	WebPort = "8080"
	// Version of the tool
	Version = "1.0.0"
	// Build machine
	// fmt.Printf("Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	// fmt.Printf("Go Version: %s\n", GO_VERSION)
)

// LogEntry represents a single log entry
type LogEntry struct {
	Timestamp   string
	Status      string
	Comment     string
	Description string
}

func main() {
	// Set up subcommands
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "init":
		initLog()
	case "write":
		writeLogEntry()
	case "webgraph":
		startWebServer()
	case "help":
		printHelp()
	case "-h", "--help":
		printHelp()
	case "-v", "--version", "version":
		printVersion()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		fmt.Println("Run 'mklog help' for usage information")
		os.Exit(1)
	}
}

// print version displays the version information
func printVersion() {
	fmt.Printf("Mklog version %s\n", Version)
	fmt.Printf("Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Go Version: %s\n", runtime.Version())
	fmt.Printf("Build Date: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("Documentation: https://github.com/ahhzaky/mklog\n")
}

// printHelp displays the help information
func printHelp() {
	helpText := `
MKLOG - Project Log Management Tool
Version: ` + Version + `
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

// initLog initializes a new log file if it doesn't exist
func initLog() {
	// Check if log file already exists
	if fileExists(LogFileName) {
		fmt.Printf("Log file %s already exists\n", LogFileName)
		return
	}

	file, err := os.Create(LogFileName)
	if err != nil {
		log.Fatalf("Failed to create log file: %v", err)
	}
	defer file.Close()

	// Write header to the log file
	_, err = file.WriteString("File Log manager\n")
	if err != nil {
		log.Fatalf("Failed to write to log file: %v", err)
	}

	fmt.Printf("Log file %s created successfully\n", LogFileName)
}

// writeLogEntry adds a new entry to the log file
func writeLogEntry() {
	// Create a new FlagSet for the write command
	writeCmd := flag.NewFlagSet("write", flag.ExitOnError)

	// Define flags for the write command
	comment := writeCmd.String("c", "", "Comment for the log entry (required)")
	description := writeCmd.String("d", DefaultDescription, "Description for the log entry")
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
	if !fileExists(LogFileName) {
		fmt.Printf("Error: Log file %s doesn't exist. Please run 'mklog init' first.\n", LogFileName)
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
	timestamp := time.Now().Format(DateTimeFormat)

	// Create log entry line
	logLine := fmt.Sprintf("[%s] [%s] [\"%s\"] [\"%s\"]\n",
		timestamp, status, *comment, *description)

	// Append to log file
	file, err := os.OpenFile(LogFileName, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer file.Close()

	if _, err := file.WriteString(logLine); err != nil {
		log.Fatalf("Failed to write to log file: %v", err)
	}

	fmt.Printf("Log entry added successfully with status: %s\n", status)
}

// startWebServer starts a web server to display log contents
func startWebServer() {
	// Parse web server specific flags
	webCmd := flag.NewFlagSet("webgraph", flag.ExitOnError)
	port := webCmd.String("port", WebPort, "Port to run the web server on")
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
	if !fileExists(LogFileName) {
		fmt.Printf("Error: Log file %s doesn't exist. Please run 'mklog init' first.\n", LogFileName)
		os.Exit(1)
	}

	// Set up HTTP server
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/style.css", handleCSS)
	http.HandleFunc("/refresh", handleRefresh)

	fmt.Printf("Starting web server at http://localhost:%s\n", *port)
	fmt.Println("Press Ctrl+C to stop the server")
	if err := http.ListenAndServe(":"+*port, nil); err != nil {
		log.Fatalf("Failed to start web server: %v", err)
	}
}

// handleRefresh handles manual refresh requests
func handleRefresh(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// handleRoot handles the root path request
func handleRoot(w http.ResponseWriter, r *http.Request) {
	logs, err := readLogEntries()
	if err != nil {
		http.Error(w, "Error reading log file", http.StatusInternalServerError)
		return
	}

	// HTML template
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Project Log Manager</title>
    <link rel="stylesheet" href="/style.css">
	<link rel="icon" href="https://go.dev/images/favicon-gopher.svg" type="image/svg+xml">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
</head>
<body>
    <div class="container">
        <h1>Project Log Manager</h1>
        <div class="controls">
            <button onclick="window.location.href='/refresh'" class="refresh-btn">Refresh</button>
            <p class="log-count">Total entries: {{len .Logs}}</p>
        </div>
        <div class="table-container">
            <table>
                <thead>
                    <tr>
                        <th>Timestamp</th>
                        <th>Status</th>
                        <th>Comment</th>
                        <th>Description</th>
                    </tr>
                </thead>
                <tbody>
                   {{range .Logs}}
                    <tr class="status-{{.Status}}">
                        <td>{{.Timestamp}}</td>
                        <td>{{.Status}}</td>
                        <td>{{.Comment}}</td>
                        <td>{{.Description}}</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
        </div>
        <div class="legend">
            <div><span class="legend-color approve"></span> Approve</div>
            <div><span class="legend-color reject"></span> Reject</div>
            <div><span class="legend-color prepare"></span> Prepare</div>
        </div>
        <footer>
            <p>MKLOG - Project Log Management Tool v{{.Version}}</p>
			<p>Created MK Log by: <a href="https://github.com/ahhzaky">ahhzaky</a></p>
        </footer>
    </div>
</body>
</html>
`

	type TemplateData struct {
		Logs    []LogEntry
		Version string
	}

	data := TemplateData{
		Logs:    logs,
		Version: Version,
	}

	t, err := template.New("logs").Funcs(template.FuncMap{
		"len": func(v []LogEntry) int {
			return len(v)
		},
	}).Parse(tmpl)
	if err != nil {
		http.Error(w, "Template parsing error", http.StatusInternalServerError)
		return
	}

	if err := t.Execute(w, data); err != nil {
		http.Error(w, "Template execution error", http.StatusInternalServerError)
	}
}

// handleCSS handles the CSS file request
func handleCSS(w http.ResponseWriter, r *http.Request) {
	css := `
body {
    font-family: Arial, sans-serif;
    margin: 0;
    padding: 0;
    background-color: #f5f5f5;
}
.container {
    width: 90%;
    margin: 20px auto;
    padding: 20px;
    background-color: white;
    border-radius: 5px;
    box-shadow: 0 0 10px rgba(0,0,0,0.1);
}
h1 {
    color: #333;
    text-align: center;
    margin-bottom: 20px;
}
.controls {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 15px;
}
.refresh-btn {
    padding: 8px 15px;
    background-color: #4CAF50;
    color: white;
    border: none;
    border-radius: 4px;
    cursor: pointer;
}
.refresh-btn:hover {
    background-color: #45a049;
}
.log-count {
    margin: 0;
    font-weight: bold;
}
.table-container {
    overflow-x: auto;
    margin-bottom: 20px;
}
table {
    width: 100%;
    border-collapse: collapse;
}
th, td {
    padding: 12px 15px;
    text-align: left;
    border-bottom: 1px solid #ddd;
}
th {
    background-color: #f2f2f2;
    font-weight: bold;
}
tr:hover {
    background-color: #f9f9f9;
}
.status-Approve {
    border-left: 5px solid #4CAF50;
}
.status-Reject {
    border-left: 5px solid #f44336;
}
.status-Prepare {
    border-left: 5px solid #2196F3;
}
.legend {
    display: flex;
    justify-content: center;
    gap: 20px;
    margin: 20px 0;
}
.legend div {
    display: flex;
    align-items: center;
}
.legend-color {
    display: inline-block;
    width: 20px;
    height: 20px;
    margin-right: 5px;
    border-radius: 3px;
}
.legend-color.approve {
    background-color: #4CAF50;
}
.legend-color.reject {
    background-color: #f44336;
}
.legend-color.prepare {
    background-color: #2196F3;
}
footer {
    text-align: center;
    margin-top: 30px;
    color: #666;
    font-size: 0.9em;
}
@media (max-width: 768px) {
    .container {
        width: 95%;
        padding: 10px;
    }
    th, td {
        padding: 8px 10px;
    }
}
`
	w.Header().Set("Content-Type", "text/css")
	fmt.Fprint(w, css)
}

// readLogEntries reads all entries from the log file
func readLogEntries() ([]LogEntry, error) {
	file, err := os.Open(LogFileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var entries []LogEntry
	isFirstLine := true

	for scanner.Scan() {
		line := scanner.Text()
		// Skip the header line
		if isFirstLine {
			isFirstLine = false
			continue
		}

		// Parse log entry
		entry, err := parseLogEntry(line)
		if err != nil {
			continue // Skip malformed entries
		}
		entries = append(entries, entry)
	}

	// Sort entries in reverse chronological order (newest first)
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}

	return entries, scanner.Err()
}

// parseLogEntry parses a log line into a LogEntry struct
func parseLogEntry(line string) (LogEntry, error) {
	var entry LogEntry

	// Simple parsing based on brackets
	timestampStart := strings.Index(line, "[")
	timestampEnd := strings.Index(line, "]")
	if timestampStart == -1 || timestampEnd == -1 || timestampStart >= timestampEnd {
		return entry, fmt.Errorf("invalid timestamp format")
	}
	entry.Timestamp = line[timestampStart+1 : timestampEnd]

	// Extract status
	statusStart := strings.Index(line[timestampEnd+1:], "[") + timestampEnd + 1
	statusEnd := strings.Index(line[statusStart:], "]") + statusStart
	if statusStart == -1 || statusEnd == -1 || statusStart >= statusEnd {
		return entry, fmt.Errorf("invalid status format")
	}
	entry.Status = line[statusStart+1 : statusEnd]

	// Extract comment
	commentStart := strings.Index(line[statusEnd+1:], "[") + statusEnd + 1
	commentEnd := strings.Index(line[commentStart:], "]") + commentStart
	if commentStart == -1 || commentEnd == -1 || commentStart >= commentEnd {
		return entry, fmt.Errorf("invalid comment format")
	}
	// Remove quotes from comment
	comment := line[commentStart+1 : commentEnd]
	entry.Comment = strings.Trim(comment, "\"")

	// Extract description
	descStart := strings.Index(line[commentEnd+1:], "[") + commentEnd + 1
	descEnd := strings.Index(line[descStart:], "]") + descStart
	if descStart == -1 || descEnd == -1 || descStart >= descEnd {
		return entry, fmt.Errorf("invalid description format")
	}
	// Remove quotes from description
	description := line[descStart+1 : descEnd]
	entry.Description = strings.Trim(description, "\"")

	return entry, nil
}

// fileExists checks if a file exists
func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// getExecutablePath returns the directory of the executable
func getExecutablePath() (string, error) {
	ex, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(ex), nil
}
