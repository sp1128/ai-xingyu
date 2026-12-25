package contract

import "time"

// ListFilter 查询订单列表的过滤条件。
type ListFilter struct {
	Page           int
	PageSize       int
	UserID         uint
	UserKeyword    string
	Keyword        string // 统一搜索：订单号、游客邮箱、用户、商品名称任一命中（仅后台列表使用）
	Status         string // 后台列表支持英文逗号分隔的多个状态
	OrderNo        string
	GuestEmail     string
	ProductKeyword string
	CreatedFrom    *time.Time
	CreatedTo      *time.Time
	SortBy         string
	SortOrder      string
}

// TenantScope 表示前台订单查询的分销租户范围。
//
// ResellerID == nil 明确表示主站范围: orders.reseller_id IS NULL。
// 后台列表不要使用该结构，后台 nil 语义是“不按分销商过滤”。
type TenantScope struct {
	ResellerID *uint
}

// RefundRecordListFilter 查询订单退款记录的过滤条件。
type RefundRecordListFilter struct {
	Page           int
	PageSize       int
	UserID         uint
	UserKeyword    string
	OrderNo        string
	GuestEmail     string
	ProductKeyword string
	CreatedFrom    *time.Time
	CreatedTo      *time.Time
}
