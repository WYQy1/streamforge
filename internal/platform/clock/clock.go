package clock

import "time"

// Clock 用来隔离 time.Now()，让"宽限期 10 秒""7 天过期"这类逻辑可以被确定性测试。
type Clock interface {
	Now() time.Time
}

type system struct{}

func System() Clock { return system{} }

func (system) Now() time.Time { return time.Now() }
