package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/v3/process"
)

// ProcessInfo represents information about a process
type ProcessInfo struct {
	PID        int32   `json:"pid"`
	Name       string  `json:"name"`
	Username   string  `json:"username"`
	Status     string  `json:"status"`
	CPUPercent float64 `json:"cpuPercent"`
	MemPercent float32 `json:"memPercent"`
	Command    string  `json:"command,omitempty"`
}

// ListProcesses returns a list of running processes
func ListProcesses(c *gin.Context) {
	pids, err := process.Pids()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var processes []ProcessInfo
	for _, pid := range pids {
		p, err := process.NewProcess(pid)
		if err != nil {
			continue
		}

		name, _ := p.Name()
		user, _ := p.Username()
		status, _ := p.Status()
		cpuPercent, _ := p.CPUPercent()
		memPercent, _ := p.MemoryPercent()

		processInfo := ProcessInfo{
			PID:        pid,
			Name:       name,
			Username:   user,
			Status:     strings.Join(status, " "),
			CPUPercent: cpuPercent,
			MemPercent: memPercent,
		}

		processes = append(processes, processInfo)
	}

	c.JSON(http.StatusOK, processes)
}

// GetProcessInfo returns detailed information about a specific process
func GetProcessInfo(c *gin.Context) {
	pidStr := c.Param("pid")
	pid, err := strconv.ParseInt(pidStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid process ID"})
		return
	}

	p, err := process.NewProcess(int32(pid))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Process not found"})
		return
	}

	name, _ := p.Name()
	user, _ := p.Username()
	status, _ := p.Status()
	cpuPercent, _ := p.CPUPercent()
	memPercent, _ := p.MemoryPercent()
	cmdline, _ := p.Cmdline()
	createdTime, _ := p.CreateTime()

	c.JSON(http.StatusOK, gin.H{
		"pid":         pid,
		"name":        name,
		"username":    user,
		"status":      status,
		"cpuPercent":  cpuPercent,
		"memPercent":  memPercent,
		"command":     cmdline,
		"createdTime": createdTime,
	})
}

// KillProcess terminates a process by its PID
func KillProcess(c *gin.Context) {
	pidStr := c.Param("pid")
	pid, err := strconv.ParseInt(pidStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid process ID"})
		return
	}

	p, err := process.NewProcess(int32(pid))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Process not found"})
		return
	}

	// Check if the process exists
	if exists, _ := p.IsRunning(); !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Process not found"})
		return
	}

	// Get signal type from query parameters, default to SIGTERM
	signalName := c.DefaultQuery("signal", "SIGTERM")
	var signal syscall.Signal

	switch signalName {
	case "SIGKILL":
		signal = syscall.SIGKILL
	case "SIGINT":
		signal = syscall.SIGINT
	case "SIGHUP":
		signal = syscall.SIGHUP
	default:
		signal = syscall.SIGTERM
	}

	err = p.SendSignal(signal)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to kill process: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Process %d terminated with signal %s", pid, signalName),
	})
}
