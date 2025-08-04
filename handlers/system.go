package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// SystemInfo represents general system information
type SystemInfo struct {
	Hostname        string `json:"hostname"`
	OS              string `json:"os"`
	Platform        string `json:"platform"`
	PlatformFamily  string `json:"platformFamily"`
	PlatformVersion string `json:"platformVersion"`
	KernelVersion   string `json:"kernelVersion"`
	KernelArch      string `json:"kernelArch"`
	Uptime          uint64 `json:"uptime"`
	TimeZone        string `json:"timezone"`
}

// GetSystemInfo returns general system information
func GetSystemInfo(c *gin.Context) {
	info, err := host.Info()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	sysInfo := SystemInfo{
		Hostname:        info.Hostname,
		OS:              info.OS,
		Platform:        info.Platform,
		PlatformFamily:  info.PlatformFamily,
		PlatformVersion: info.PlatformVersion,
		KernelVersion:   info.KernelVersion,
		KernelArch:      info.KernelArch,
		Uptime:          info.Uptime,
		TimeZone:        "Not Implemented",
	}

	c.JSON(http.StatusOK, sysInfo)
}

// GetCPUInfo returns CPU information
func GetCPUInfo(c *gin.Context) {
	cpuInfo, err := cpu.Info()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	cpuPercent, err := cpu.Percent(0, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"info":  cpuInfo,
		"usage": cpuPercent,
	})
}

// GetMemoryInfo returns memory usage information
func GetMemoryInfo(c *gin.Context) {
	virtualMem, err := mem.VirtualMemory()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	swapMem, err := mem.SwapMemory()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"virtual": virtualMem,
		"swap":    swapMem,
	})
}

// GetDiskInfo returns disk usage information
func GetDiskInfo(c *gin.Context) {
	partitions, err := disk.Partitions(true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var diskInfos []interface{}
	for _, partition := range partitions {
		usage, err := disk.Usage(partition.Mountpoint)
		if err != nil {
			continue
		}
		diskInfos = append(diskInfos, gin.H{
			"device":      partition.Device,
			"mountPoint":  partition.Mountpoint,
			"fsType":      partition.Fstype,
			"total":       usage.Total,
			"free":        usage.Free,
			"used":        usage.Used,
			"usedPercent": usage.UsedPercent,
		})
	}

	c.JSON(http.StatusOK, diskInfos)
}

// GetNetworkInfo returns network interface information
func GetNetworkInfo(c *gin.Context) {
	interfaces, err := net.Interfaces()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ioCounters, err := net.IOCounters(true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"interfaces": interfaces,
		"io":         ioCounters,
	})
}
