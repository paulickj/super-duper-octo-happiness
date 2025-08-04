package handlers

import (
	"bytes"
	"fmt"
	"net/http"
	"os/exec"
	"strings"

	"github.com/gin-gonic/gin"
)

// ServiceInfo represents information about a system service
type ServiceInfo struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Description string `json:"description"`
	Active      bool   `json:"active"`
}

// ListServices returns a list of system services
func ListServices(c *gin.Context) {
	// Use systemctl to list services
	cmd := exec.Command("systemctl", "list-units", "--type=service", "--all", "--no-legend")
	output, err := cmd.CombinedOutput()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	services := parseServiceList(string(output))
	c.JSON(http.StatusOK, services)
}

// parseServiceList parses the output of systemctl list-units
func parseServiceList(output string) []ServiceInfo {
	var services []ServiceInfo

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		serviceName := strings.TrimSuffix(fields[0], ".service")
		status := fields[2]
		description := strings.Join(fields[4:], " ")

		services = append(services, ServiceInfo{
			Name:        serviceName,
			Status:      status,
			Description: description,
			Active:      status == "active",
		})
	}

	return services
}

// GetServiceStatus returns status information for a specific service
func GetServiceStatus(c *gin.Context) {
	serviceName := c.Param("service")

	// Validate the service name to prevent command injection
	if !isValidServiceName(serviceName) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid service name"})
		return
	}

	// Get service status
	cmd := exec.Command("systemctl", "status", fmt.Sprintf("%s.service", serviceName))
	output, err := cmd.CombinedOutput()

	// Check if a service exists
	if err != nil && bytes.Contains(output, []byte("could not be found")) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
		return
	}

	// Get service properties
	isActive := bytes.Contains(output, []byte("Active: active"))
	status := "inactive"
	if isActive {
		status = "active"
	}

	c.JSON(http.StatusOK, gin.H{
		"name":    serviceName,
		"status":  status,
		"active":  isActive,
		"details": string(output),
	})
}

// StartService starts a system service
func StartService(c *gin.Context) {
	serviceName := c.Param("service")

	// Validate the service name to prevent command injection
	if !isValidServiceName(serviceName) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid service name"})
		return
	}

	// Start service
	cmd := exec.Command("systemctl", "start", fmt.Sprintf("%s.service", serviceName))
	output, err := cmd.CombinedOutput()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"output":  string(output),
			"service": serviceName,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Service %s started successfully", serviceName),
		"service": serviceName,
	})
}

// StopService stops a system service
func StopService(c *gin.Context) {
	serviceName := c.Param("service")

	// Validate the service name to prevent command injection
	if !isValidServiceName(serviceName) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid service name"})
		return
	}

	// Stop service
	cmd := exec.Command("systemctl", "stop", fmt.Sprintf("%s.service", serviceName))
	output, err := cmd.CombinedOutput()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"output":  string(output),
			"service": serviceName,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Service %s stopped successfully", serviceName),
		"service": serviceName,
	})
}

// RestartService restarts a system service
func RestartService(c *gin.Context) {
	serviceName := c.Param("service")

	// Validate the service name to prevent command injection
	if !isValidServiceName(serviceName) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid service name"})
		return
	}

	// Restart service
	cmd := exec.Command("systemctl", "restart", fmt.Sprintf("%s.service", serviceName))
	output, err := cmd.CombinedOutput()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"output":  string(output),
			"service": serviceName,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Service %s restarted successfully", serviceName),
		"service": serviceName,
	})
}

// isValidServiceName validates a service name to prevent command injection
func isValidServiceName(name string) bool {
	// Validate that the service name contains only alphanumeric characters, dash, underscore, and dot
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_' || char == '.') {
			return false
		}
	}
	return true
}
