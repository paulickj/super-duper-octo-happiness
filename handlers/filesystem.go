package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// FileInfo represents information about a file or directory
type FileInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	Mode    string `json:"mode"`
	ModTime string `json:"modTime"`
	IsDir   bool   `json:"isDir"`
}

// cleanPath ensures the path is safe and normalized
func cleanPath(path string) string {
	// Remove the API prefix
	path = strings.TrimPrefix(path, "/fs/list")
	path = strings.TrimPrefix(path, "/fs/read")
	path = strings.TrimPrefix(path, "/fs/write")
	path = strings.TrimPrefix(path, "/fs/mkdir")
	path = strings.TrimPrefix(path, "/fs")

	// Clean the path to avoid directory traversal attacks
	return filepath.Clean(path)
}

// ListFiles lists files and directories in the specified path
func ListFiles(c *gin.Context) {
	requestPath := c.Param("path")
	path := cleanPath(requestPath)

	// Check if a path exists
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Path does not exist"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// If a path is a file, return its info
	if !info.IsDir() {
		fileInfo := FileInfo{
			Name:    filepath.Base(path),
			Path:    path,
			Size:    info.Size(),
			Mode:    info.Mode().String(),
			ModTime: info.ModTime().Format("2006-01-02 15:04:05"),
			IsDir:   false,
		}
		c.JSON(http.StatusOK, []FileInfo{fileInfo})
		return
	}

	// Read directory contents
	files, err := os.ReadDir(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var fileInfos []FileInfo
	for _, file := range files {
		info, err := file.Info()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		fileInfos = append(fileInfos, FileInfo{
			Name:    info.Name(),
			Path:    filepath.Join(path, info.Name()),
			Size:    info.Size(),
			Mode:    info.Mode().String(),
			ModTime: info.ModTime().Format("2006-01-02 15:04:05"),
			IsDir:   info.IsDir(),
		})
	}

	c.JSON(http.StatusOK, fileInfos)
}

// ReadFile reads the contents of a file
func ReadFile(c *gin.Context) {
	requestPath := c.Param("path")
	path := cleanPath(requestPath)

	// Check if a path exists and is a file
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "File does not exist"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	if info.IsDir() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Path is a directory, not a file"})
		return
	}

	// Check file size
	if info.Size() > 10*1024*1024 { // 10MB limit
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "File too large (max 10MB)"})
		return
	}

	// Read a file
	data, err := os.ReadFile(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Detect file type and set content type
	contentType := http.DetectContentType(data)
	if strings.HasPrefix(contentType, "text/") || strings.Contains(contentType, "json") {
		// For text files, return the content directly
		c.JSON(http.StatusOK, gin.H{
			"name":    filepath.Base(path),
			"path":    path,
			"size":    info.Size(),
			"modTime": info.ModTime().Format("2006-01-02 15:04:05"),
			"content": string(data),
		})
	} else {
		// For binary files, return file info and a download URL
		c.JSON(http.StatusOK, gin.H{
			"name":        filepath.Base(path),
			"path":        path,
			"size":        info.Size(),
			"modTime":     info.ModTime().Format("2006-01-02 15:04:05"),
			"contentType": contentType,
			"isBinary":    true,
			"message":     "Binary file detected. Use appropriate tools to download.",
		})
	}
}

// WriteFile writes content to a file
func WriteFile(c *gin.Context) {
	requestPath := c.Param("path")
	path := cleanPath(requestPath)

	// Parse request
	var request struct {
		Content string `json:"content"`
		Mode    int    `json:"mode,omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Ensure parent directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to create directory: %v", err)})
		return
	}

	// Set default file permission if not provided
	fileMode := os.FileMode(0644)
	if request.Mode != 0 {
		fileMode = os.FileMode(request.Mode)
	}

	// Write the file
	err := os.WriteFile(path, []byte(request.Content), fileMode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get file info
	info, err := os.Stat(path)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "File written successfully, but couldn't retrieve file info",
			"path":    path,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "File written successfully",
		"path":    path,
		"size":    info.Size(),
		"mode":    info.Mode().String(),
		"modTime": info.ModTime().Format("2006-01-02 15:04:05"),
	})
}

// DeleteFile deletes a file or directory
func DeleteFile(c *gin.Context) {
	requestPath := c.Param("path")
	path := cleanPath(requestPath)

	// Check if a path exists
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Path does not exist"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Check if recursive delete is requested for directories
	recursive := c.DefaultQuery("recursive", "false") == "true"

	// Delete the file or directory
	var removeErr error
	if recursive {
		removeErr = os.RemoveAll(path)
	} else {
		removeErr = os.Remove(path)
	}

	if removeErr != nil {
		if os.IsPermission(removeErr) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		} else if strings.Contains(removeErr.Error(), "directory not empty") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Directory not empty. Use recursive=true to delete non-empty directories"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": removeErr.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("%s deleted successfully", path),
	})
}

// CreateDirectory creates a new directory
func CreateDirectory(c *gin.Context) {
	requestPath := c.Param("path")
	path := cleanPath(requestPath)

	// Parse request
	var request struct {
		Mode int `json:"mode,omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		// If JSON parsing fails, proceed with defaults
		request.Mode = 0755
	}

	// Set the default directory permission if not provided
	dirMode := os.FileMode(0755)
	if request.Mode != 0 {
		dirMode = os.FileMode(request.Mode)
	}

	// Create the directory
	err := os.MkdirAll(path, dirMode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get directory info
	info, err := os.Stat(path)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Directory created successfully, but couldn't retrieve directory info",
			"path":    path,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Directory created successfully",
		"path":    path,
		"mode":    info.Mode().String(),
		"modTime": info.ModTime().Format("2006-01-02 15:04:05"),
	})
}
