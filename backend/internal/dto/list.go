package dto

// PageQuery holds the paging part of every list request.
type PageQuery struct {
	Page     int `form:"page,default=1" binding:"min=1,max=100000"`
	PageSize int `form:"pageSize,default=10" binding:"min=1,max=100"`
}

// PageResponse is one page of a list.
type PageResponse[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"` // number of all matches, on all pages
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

// The named types below exist only for the API documentation, which cannot describe
// PageResponse[T] directly.
type (
	TenantPage       = PageResponse[TenantResponse]
	ActivityPage     = PageResponse[ActivityResponse]
	SupportGrantPage = PageResponse[SupportGrantResponse]
)
