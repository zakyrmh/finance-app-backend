package services

import (
	"context"
	"finance-app/models"
)

// CategoryRepository interface untuk dependency inversion dan testability
type CategoryRepository interface {
	Create(ctx context.Context, category *models.Category) error
	GetAllByUserID(ctx context.Context, userID string) ([]models.Category, error)
	Update(ctx context.Context, id string, userID string, name string) error
	Delete(ctx context.Context, id string, userID string) error
	HasTransactions(ctx context.Context, categoryID string) (bool, error)
}

type CategoryService struct {
	repo CategoryRepository
}

func NewCategoryService(repo CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) CreateCategory(ctx context.Context, req models.CategoryCreateRequest) (models.Category, error) {
	if req.Name == "" || req.UserID == "" {
		return models.Category{}, models.ErrBadRequest("nama kategori dan user id wajib diisi")
	}
	if req.Type != "income" && req.Type != "expense" && req.Type != "transfer" {
		return models.Category{}, models.ErrBadRequest("tipe kategori harus 'income', 'expense', atau 'transfer'")
	}

	category := models.Category{
		UserID: req.UserID,
		Name:   req.Name,
		Type:   req.Type,
	}

	err := s.repo.Create(ctx, &category)
	return category, err
}

func (s *CategoryService) GetUserCategories(ctx context.Context, userID string) ([]models.Category, error) {
	if userID == "" {
		return nil, models.ErrBadRequest("user id tidak valid")
	}
	return s.repo.GetAllByUserID(ctx, userID)
}

func (s *CategoryService) UpdateCategory(ctx context.Context, id string, userID string, req models.CategoryUpdateRequest) error {
	if req.Name == "" {
		return models.ErrBadRequest("nama kategori tidak boleh kosong")
	}
	return s.repo.Update(ctx, id, userID, req.Name)
}

func (s *CategoryService) DeleteCategory(ctx context.Context, id string, userID string) error {
	hasTrx, err := s.repo.HasTransactions(ctx, id)
	if err != nil {
		return err
	}
	if hasTrx {
		return models.ErrConflict("kategori tidak bisa dihapus karena masih digunakan dalam riwayat transaksi")
	}
	return s.repo.Delete(ctx, id, userID)
}
