// Package pagination 放与具体业务无关的分页类型。
// 之所以单独成包：这类类型既被 service 用、也被 repository 用，
// 放 model 会污染表结构定义，放 service 又会让 repository 反向依赖业务层。
package pagination

import "time"

// Cursor 是 keyset 分页的游标，指向上一页最后一条的 (created_at, id)。
// 两个字段一起才能唯一定位一行，单独用时间会在同一毫秒并发写入时跳数据。
type Cursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        uint64    `json:"id"`
}

// Page 用泛型是因为关注流、评论列表以后都要同一套形状，不必每种资源写一遍。
// 注意：Page 只在内部传输，NextCursor 是结构化游标，对外必须由 handler 编码成
// 不透明字符串（见 handler.encodeNextCursor），不要直接 response.Ok(page)。
type Page[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *Cursor `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}

// ScoreCursor 是带分数排序的 keyset 游标：定位上一页最后一条的 (score, id)。
type ScoreCursor struct {
	Score int64  `json:"score"`
	ID    uint64 `json:"id"`
}

type RankedPage[T any] struct {
	Items      []T
	NextCursor *ScoreCursor
	HasMore    bool
}
