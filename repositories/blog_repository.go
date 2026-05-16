package repositories

import (
	"github.com/learnwithfair/blog-api/models"
	"gorm.io/gorm"
)

type BlogRepository interface {
	Create(blog *models.Blog) error
	FindAll(offset, limit int, search string) ([]models.Blog, int64, error)
	FindByID(id string) (*models.Blog, error)
	FindBySlug(slug string) (*models.Blog, error)
	Update(blog *models.Blog) error
	Delete(blog *models.Blog) error
	SlugExists(slug string) bool
}

type blogRepository struct {
	db *gorm.DB
}

func NewBlogRepository(db *gorm.DB) BlogRepository {
	return &blogRepository{db: db}
}

func (r *blogRepository) Create(blog *models.Blog) error {
	return r.db.Create(blog).Error
}

func (r *blogRepository) FindAll(offset, limit int, search string) ([]models.Blog, int64, error) {
	var blogs []models.Blog
	var total int64

	query := r.db.Model(&models.Blog{}).Preload("User")

	if search != "" {
		query = query.Where("title ILIKE ?", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&blogs).Error
	return blogs, total, err
}

func (r *blogRepository) FindByID(id string) (*models.Blog, error) {
	var blog models.Blog
	err := r.db.Preload("User").Where("id = ?", id).First(&blog).Error
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *blogRepository) FindBySlug(slug string) (*models.Blog, error) {
	var blog models.Blog
	err := r.db.Preload("User").Where("slug = ?", slug).First(&blog).Error
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *blogRepository) Update(blog *models.Blog) error {
	return r.db.Save(blog).Error
}

func (r *blogRepository) Delete(blog *models.Blog) error {
	return r.db.Delete(blog).Error
}

func (r *blogRepository) SlugExists(slug string) bool {
	var count int64
	r.db.Model(&models.Blog{}).Where("slug = ?", slug).Count(&count)
	return count > 0
}
