package web

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/ahhzaky/mklog/internal/config"
	"github.com/ahhzaky/mklog/internal/log"
	"github.com/ahhzaky/mklog/pkg/types"
)

// handleRefresh handles manual refresh requests
func HandleRefresh(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// handleRoot handles the root path request
func HandleRoot(w http.ResponseWriter, r *http.Request) {
	logs, err := log.ReadLogEntries()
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
		Logs    []types.LogEntry
		Version string
	}

	data := TemplateData{
		Logs:    logs,
		Version: config.Version,
	}

	t, err := template.New("logs").Funcs(template.FuncMap{
		"len": func(v []types.LogEntry) int {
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
func HandleCSS(w http.ResponseWriter, r *http.Request) {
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
