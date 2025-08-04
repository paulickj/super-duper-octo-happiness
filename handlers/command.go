package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ExecuteCommandRequest represents a command execution request
type ExecuteCommandRequest struct {
	Command string   `json:"command" binding:"required"`
	Args    []string `json:"args,omitempty"`
	Timeout int      `json:"timeout,omitempty"`
}

// ExecuteCommand executes a shell command and returns the output
func ExecuteCommand(c *gin.Context) {
	var request ExecuteCommandRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate command
	if strings.TrimSpace(request.Command) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Command cannot be empty"})
		return
	}

	// Set default timeout if not specified
	timeout := 30 // default 30 seconds
	if request.Timeout > 0 {
		timeout = request.Timeout
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	// Create command
	cmd := exec.CommandContext(ctx, request.Command, request.Args...)

	// Capture stdout and stderr
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Execute command
	err := cmd.Run()

	// Check for timeout
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		c.JSON(http.StatusRequestTimeout, gin.H{
			"status":  "timeout",
			"message": fmt.Sprintf("Command execution timed out after %d seconds", timeout),
			"command": request.Command,
			"args":    request.Args,
			"stdout":  stdout.String(),
			"stderr":  stderr.String(),
		})
		return
	}

	// Check for execution errors
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":   "error",
			"error":    err.Error(),
			"exitCode": cmd.ProcessState.ExitCode(),
			"command":  request.Command,
			"args":     request.Args,
			"stdout":   stdout.String(),
			"stderr":   stderr.String(),
		})
		return
	}

	// Return success response
	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"command":  request.Command,
		"args":     request.Args,
		"stdout":   stdout.String(),
		"stderr":   stderr.String(),
		"exitCode": cmd.ProcessState.ExitCode(),
	})
}
