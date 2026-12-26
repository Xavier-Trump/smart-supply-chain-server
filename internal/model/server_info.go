package model

// ServerInfo 服务器监控快照，容量单位为字节，使用率为百分比
type ServerInfo struct {
	CPU     ServerCPU     `json:"cpu"`
	Memory  ServerMemory  `json:"memory"`
	Disks   []ServerDisk  `json:"disks"`
	Runtime ServerRuntime `json:"runtime"`
}

type ServerCPU struct {
	Cores int     `json:"cores"`
	Usage float64 `json:"usage"`
}

type ServerMemory struct {
	Total uint64  `json:"total"`
	Used  uint64  `json:"used"`
	Usage float64 `json:"usage"`
}

type ServerDisk struct {
	Path   string  `json:"path"`
	FSType string  `json:"fsType"`
	Total  uint64  `json:"total"`
	Used   uint64  `json:"used"`
	Usage  float64 `json:"usage"`
}

// ServerRuntime 当前 Go 服务的运行信息，运行时长单位为秒
type ServerRuntime struct {
	Version    string `json:"version"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	Goroutines int    `json:"goroutines"`
	HeapAlloc  uint64 `json:"heapAlloc"`
	Uptime     int64  `json:"uptime"`
}
