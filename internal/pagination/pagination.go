// Package pagination 放与具体业务无关的分页类型。
// 之所以单独成包：这类类型既被 service 用、也被 repository 用，
// 放 model 会污染表结构定义，放 service 又会让 repository 反向依赖业务层。
package pagination

import "time"

// Cursor 是 keyset 分页的游标，指向上一页最后一条的 (created_at, id)。
// 两个字段一起才能唯一定位一行，单独用时间会在同一毫秒并发写入时跳数据。
type Cursor struct {
	CreatedAt time.Time
	ID        uint64
}

// Page 用泛型是因为关注流、评论列表以后都要同一套形状，不必每种资源写一遍。
type Page[T any] struct {
	Items      []T
	NextCursor *Cursor
	HasMore    bool
}
