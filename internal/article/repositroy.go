package article

import (
	"gorm.io/gorm"
)

type ArticleRepository interface {
	FindAll() ([]Article, error)
	FindByID(id uint) (Article, error)
	FindWithFields(param ArticlePaginationParams) ([]Article, int64, error)
}

type articleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) ArticleRepository {
	return &articleRepository{db: db}
}

func (r *articleRepository) FindAll() ([]Article, error) {
	var articles []Article
	err := r.db.Find(&articles).Error
	return articles, err
}

func (r *articleRepository) FindByID(id uint) (Article, error) {
	var article Article
	err := r.db.First(&article, id).Error
	return article, err
}

func (r *articleRepository) FindWithFields(param ArticlePaginationParams) ([]Article, int64, error) {
	var articles []Article
	var totalData int64

	query := r.db.Model(&Article{})

	// filter pencariaon
	if param.Search != "" {
		searchText := "%" + param.Search + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ?", searchText, searchText)
	}

	// hitung total data
	if err := query.Count(&totalData).Error; err != nil {
		return nil, 0, err
	}

	// fitur paginasi
	if param.Page > 0 && param.Limit > 0 {
		offset := (param.Page - 1) * param.Limit
		query = query.Offset(offset).Limit(param.Limit)
	}

	// eksekusi query final
	err := query.Find(&articles).Error
	return articles, totalData, err
}
