package repositories

// Paging says which part of a list is wanted. Pages start at 1.
type Paging struct {
	Page     int
	PageSize int
}

// offset is the number of rows before the wanted page.
func (p Paging) offset() int { return (p.Page - 1) * p.PageSize }
