package service

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

// ServerService 采集主机资源和本进程运行信息
type ServerService struct {
	startedAt time.Time
}

func NewServerService() *ServerService {
	return &ServerService{startedAt: time.Now()}
}

// GetInfo 按请求采样，避免不同用户刷新时共用上一次 CPU 采样时间
func (s *ServerService) GetInfo(ctx context.Context) (*model.ServerInfo, error) {
	usage, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, false)
	if err != nil {
		return nil, fmt.Errorf("采集 CPU 使用率失败: %w", err)
	}
	if len(usage) == 0 {
		return nil, fmt.Errorf("未获取到 CPU 使用率")
	}
	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("采集物理内存失败: %w", err)
	}
	disks := collectDisks(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return &model.ServerInfo{
		CPU: model.ServerCPU{Cores: runtime.NumCPU(), Usage: usage[0]},
		Memory: model.ServerMemory{
			Total: memory.Total, Used: memory.Used, Usage: memory.UsedPercent,
		},
		Disks: disks,
		Runtime: model.ServerRuntime{
			Version: runtime.Version(), OS: runtime.GOOS, Arch: runtime.GOARCH,
			Goroutines: runtime.NumGoroutine(), HeapAlloc: stats.HeapAlloc,
			Uptime: int64(time.Since(s.startedAt).Seconds()),
		},
	}, nil
}

// 部分挂载点可能没有读取权限，只返回可读取的分区，避免单个磁盘影响整个页面
func collectDisks(ctx context.Context) []model.ServerDisk {
	partitions, _ := disk.PartitionsWithContext(ctx, false)
	// 容器的根文件系统可能不在物理分区列表中
	if len(partitions) == 0 && runtime.GOOS != "windows" {
		partitions = []disk.PartitionStat{{Mountpoint: "/"}}
	}
	disks := make([]model.ServerDisk, 0, len(partitions))
	for _, partition := range partitions {
		if ctx.Err() != nil {
			break
		}
		usage, err := disk.UsageWithContext(ctx, partition.Mountpoint)
		if err != nil || usage.Total == 0 {
			continue
		}
		disks = append(disks, model.ServerDisk{
			Path: partition.Mountpoint, FSType: partition.Fstype,
			Total: usage.Total, Used: usage.Used, Usage: usage.UsedPercent,
		})
	}
	return disks
}
