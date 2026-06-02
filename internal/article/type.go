package article

import "time"

type Article struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Title       string     `gorm:"type:varchar(255);not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	DeletedAt   *time.Time `gorm:"index" json:"deletedAt,omitempty"`
}

type CreatedArticleRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
}

type UpdatedArticleRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
}

type ArticlePaginationParams struct {
	Search string `query:"search"`
	Page   int    `query:"page"`
	Limit  int    `query:"limit"`
}

type PaginationArticleResponse struct {
	Data      []Article `json:"data"`
	TotalData int64     `json:"totalData"`
	TotalPage int       `json:"totalPage"`
	Page      int       `json:"page"`
	Limit     int       `json:"limit"`
}
