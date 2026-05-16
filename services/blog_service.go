package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/learnwithfair/blog-api/dto"
	"github.com/learnwithfair/blog-api/models"
	"github.com/learnwithfair/blog-api/repositories"
	"github.com/learnwithfair/blog-api/utils"
	"gorm.io/gorm"
)

type BlogService interface {
	Create(userID uuid.UUID, req *dto.CreateBlogRequest) (*models.Blog, error)
	GetAll(params *dto.BlogQueryParams) ([]models.Blog, int64, error)
	GetByID(id string) (*models.Blog, error)
	GetBySlug(slug string) (*models.Blog, error)
	Update(id string, userID uuid.UUID, req *dto.UpdateBlogRequest) (*models.Blog, error)
	Delete(id string, userID uuid.UUID) error
}

type blogService struct {
	blogRepo repositories.BlogRepository
}

func NewBlogService(blogRepo repositories.BlogRepository) BlogService {
	return &blogService{blogRepo: blogRepo}
}

func (s *blogService) Create(userID uuid.UUID, req *dto.CreateBlogRequest) (*models.Blog, error) {
	slug := s.generateUniqueSlug(req.Title)

	blog := &models.Blog{
		UserID:  userID,
		Title:   req.Title,
		Slug:    slug,
		Content: req.Content,
	}

	if err := s.blogRepo.Create(blog); err != nil {
		return nil, err
	}

	return s.blogRepo.FindByID(blog.ID.String())
}

func (s *blogService) GetAll(params *dto.BlogQueryParams) ([]models.Blog, int64, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 || params.Limit > 100 {
		params.Limit = 10
	}
	offset := (params.Page - 1) * params.Limit
	return s.blogRepo.FindAll(offset, params.Limit, params.Search)
}

func (s *blogService) GetByID(id string) (*models.Blog, error) {
	blog, err := s.blogRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("blog not found")
		}
		return nil, err
	}
	return blog, nil
}

func (s *blogService) GetBySlug(slug string) (*models.Blog, error) {
	blog, err := s.blogRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("blog not found")
		}
		return nil, err
	}
	return blog, nil
}

func (s *blogService) Update(id string, userID uuid.UUID, req *dto.UpdateBlogRequest) (*models.Blog, error) {
	blog, err := s.blogRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("blog not found")
		}
		return nil, err
	}

	if blog.UserID != userID {
		return nil, errors.New("forbidden: you do not own this blog")
	}

	if req.Title != "" && req.Title != blog.Title {
		blog.Title = req.Title
		blog.Slug = s.generateUniqueSlug(req.Title)
	}

	if req.Content != "" {
		blog.Content = req.Content
	}

	if err := s.blogRepo.Update(blog); err != nil {
		return nil, err
	}

	return s.blogRepo.FindByID(blog.ID.String())
}

func (s *blogService) Delete(id string, userID uuid.UUID) error {
	blog, err := s.blogRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("blog not found")
		}
		return err
	}

	if blog.UserID != userID {
		return errors.New("forbidden: you do not own this blog")
	}

	return s.blogRepo.Delete(blog)
}

func (s *blogService) generateUniqueSlug(title string) string {
	base := utils.GenerateSlug(title)
	slug := base
	counter := 1

	for s.blogRepo.SlugExists(slug) {
		slug = utils.GenerateUniqueSlug(title, counter)
		counter++
	}

	return slug
}
