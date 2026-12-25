// Package job 放轻量的进程内周期任务。当前只是 goroutine + ticker，
// 多实例部署时重算热度分是幂等覆盖写、物理清理靠行锁与状态条件并发安全；
// 后续接 MQ / 分布式调度时可原样替换成外部调度器调用同一业务方法。
package job

import (
	"context"
	"log"
	"time"
)

// RunTicker 周期性执行 fn，直到 ctx 取消。每次执行的超时由 timeout 控制（取消时也会中断正在跑的 SQL）。
func RunTicker(ctx context.Context, name string, interval, timeout time.Duration, fn func(ctx context.Context) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, timeout)
			err := fn(runCtx)
			cancel()
			if err != nil && ctx.Err() == nil {
				log.Printf("job %s failed: %v", name, err)
			}
		}
	}
}
