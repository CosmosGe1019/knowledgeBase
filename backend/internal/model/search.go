package model

type SearchRequest struct {
	Keywords    string `json:"keywords" form:"keywords" binding:"required"`      // 搜索关键词，必填
	Page        int    `json:"page" form:"page" binding:"min=1"`                 // 页码，最小值为 1
	PageSize    int    `json:"pageSize" form:"pageSize" binding:"min=1,max=100"` // 每页数量，范围 1 到 100
	SortBy      string `json:"sortBy" form:"sortBy"`                             // 排序字段
	SortOrder   string `json:"sortOrder" form:"sortOrder"`                       // 排序顺序，如 "asc" 或 "desc"
	SearchTypes string `json:"searchTypes" form:"searchTypes"`                   // 搜索类型
}
