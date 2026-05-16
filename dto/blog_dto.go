package dto

type CreateBlogRequest struct {
	Title   string `json:"title" binding:"required,min=3,max=255"`
	Content string `json:"content" binding:"required,min=10"`
}

type UpdateBlogRequest struct {
	Title   string `json:"title" binding:"omitempty,min=3,max=255"`
	Content string `json:"content" binding:"omitempty,min=10"`
}

type BlogQueryParams struct {
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=10"`
	Search string `form:"search"`
}
