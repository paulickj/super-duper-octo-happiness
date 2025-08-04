package api

import (
	"github.com/gin-gonic/gin"
	"test-go/handlers"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine) {
	// API version group
	v1 := router.Group("/api/v1")

	// System information endpoints
	sys := v1.Group("/system")
	{
		sys.GET("/info", handlers.GetSystemInfo)
		sys.GET("/cpu", handlers.GetCPUInfo)
		sys.GET("/memory", handlers.GetMemoryInfo)
		sys.GET("/disk", handlers.GetDiskInfo)
		sys.GET("/network", handlers.GetNetworkInfo)
	}

	// Process management endpoints
	proc := v1.Group("/process")
	{
		proc.GET("/list", handlers.ListProcesses)
		proc.GET("/:pid", handlers.GetProcessInfo)
		proc.DELETE("/:pid", handlers.KillProcess)
	}

	// File system endpoints
	fs := v1.Group("/fs")
	{
		fs.GET("/list/*path", handlers.ListFiles)
		fs.GET("/read/*path", handlers.ReadFile)
		fs.POST("/write/*path", handlers.WriteFile)
		fs.DELETE("/*path", handlers.DeleteFile)
		fs.POST("/mkdir/*path", handlers.CreateDirectory)
	}

	// Command execution endpoints
	cmd := v1.Group("/command")
	{
		cmd.POST("/exec", handlers.ExecuteCommand)
	}

	// Service management endpoints
	svc := v1.Group("/service")
	{
		svc.GET("/list", handlers.ListServices)
		svc.GET("/:service", handlers.GetServiceStatus)
		svc.POST("/:service/start", handlers.StartService)
		svc.POST("/:service/stop", handlers.StopService)
		svc.POST("/:service/restart", handlers.RestartService)
	}

	// Documentation endpoint
	router.GET("/docs", handlers.GetAPIDocumentation)
}
