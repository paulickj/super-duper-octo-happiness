package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// EndpointInfo represents information about an API endpoint
type EndpointInfo struct {
	Path        string `json:"path"`
	Method      string `json:"method"`
	Description string `json:"description"`
	Parameters  string `json:"parameters,omitempty"`
	Example     string `json:"example,omitempty"`
}

// GetAPIDocumentation returns documentation for all available API endpoints
func GetAPIDocumentation(c *gin.Context) {
	documentation := map[string][]EndpointInfo{
		"system": {
			{
				Path:        "/api/v1/system/info",
				Method:      "GET",
				Description: "Get general system information",
			},
			{
				Path:        "/api/v1/system/cpu",
				Method:      "GET",
				Description: "Get CPU information and usage",
			},
			{
				Path:        "/api/v1/system/memory",
				Method:      "GET",
				Description: "Get memory information and usage",
			},
			{
				Path:        "/api/v1/system/disk",
				Method:      "GET",
				Description: "Get disk partitions and usage information",
			},
			{
				Path:        "/api/v1/system/network",
				Method:      "GET",
				Description: "Get network interfaces and usage statistics",
			},
		},
		"process": {
			{
				Path:        "/api/v1/process/list",
				Method:      "GET",
				Description: "List all running processes",
			},
			{
				Path:        "/api/v1/process/:pid",
				Method:      "GET",
				Description: "Get detailed information about a specific process",
				Parameters:  "pid: Process ID",
			},
			{
				Path:        "/api/v1/process/:pid",
				Method:      "DELETE",
				Description: "Terminate a process",
				Parameters:  "pid: Process ID, signal: Signal to send (SIGTERM, SIGKILL, etc.)",
				Example:     "DELETE /api/v1/process/1234?signal=SIGKILL",
			},
		},
		"filesystem": {
			{
				Path:        "/api/v1/fs/list/*path",
				Method:      "GET",
				Description: "List files and directories in the specified path",
				Parameters:  "path: Directory path",
				Example:     "GET /api/v1/fs/list/var/log",
			},
			{
				Path:        "/api/v1/fs/read/*path",
				Method:      "GET",
				Description: "Read the contents of a file",
				Parameters:  "path: File path",
				Example:     "GET /api/v1/fs/read/etc/hosts",
			},
			{
				Path:        "/api/v1/fs/write/*path",
				Method:      "POST",
				Description: "Write content to a file",
				Parameters:  "path: File path, content: File content, mode: File permissions (optional)",
				Example:     "POST /api/v1/fs/write/tmp/test.txt with {\"content\":\"Hello world\",\"mode\":644}",
			},
			{
				Path:        "/api/v1/fs/*path",
				Method:      "DELETE",
				Description: "Delete a file or directory",
				Parameters:  "path: File or directory path, recursive: Delete directory contents (boolean, optional)",
				Example:     "DELETE /api/v1/fs/tmp/test?recursive=true",
			},
			{
				Path:        "/api/v1/fs/mkdir/*path",
				Method:      "POST",
				Description: "Create a directory",
				Parameters:  "path: Directory path, mode: Directory permissions (optional)",
				Example:     "POST /api/v1/fs/mkdir/var/www/html/mysite with {\"mode\":755}",
			},
		},
		"command": {
			{
				Path:        "/api/v1/command/exec",
				Method:      "POST",
				Description: "Execute a shell command",
				Parameters:  "command: Command to execute, args: Command arguments, timeout: Execution timeout in seconds (optional)",
				Example:     "POST /api/v1/command/exec with {\"command\":\"ls\",\"args\": [\"-la\",\"/var\"],\"timeout\":10}",
			},
		},
		"service": {
			{
				Path:        "/api/v1/service/list",
				Method:      "GET",
				Description: "List all system services",
			},
			{
				Path:        "/api/v1/service/:service",
				Method:      "GET",
				Description: "Get status information for a specific service",
				Parameters:  "service: Service name",
				Example:     "GET /api/v1/service/nginx",
			},
			{
				Path:        "/api/v1/service/:service/start",
				Method:      "POST",
				Description: "Start a system service",
				Parameters:  "service: Service name",
				Example:     "POST /api/v1/service/nginx/start",
			},
			{
				Path:        "/api/v1/service/:service/stop",
				Method:      "POST",
				Description: "Stop a system service",
				Parameters:  "service: Service name",
				Example:     "POST /api/v1/service/nginx/stop",
			},
			{
				Path:        "/api/v1/service/:service/restart",
				Method:      "POST",
				Description: "Restart a system service",
				Parameters:  "service: Service name",
				Example:     "POST /api/v1/service/nginx/restart",
			},
		},
	}

	c.JSON(http.StatusOK, documentation)
}
