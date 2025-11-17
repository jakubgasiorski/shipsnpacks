package repositories

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"shipsnpacks/internal/models"
)

var defaultPackSeeds = []models.PackSize{
	{Label: "A (250 items)", Size: 250},
	{Label: "B (500 items)", Size: 500},
	{Label: "C (1000 items)", Size: 1000},
	{Label: "D (2000 items)", Size: 2000},
	{Label: "E (5000 items)", Size: 5000},
}

type PackSizeRepository struct {
	db *gorm.DB
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&models.PackSize{})
}

func NewPackSizeRepository(db *gorm.DB) *PackSizeRepository {
	return &PackSizeRepository{db: db}
}

func (r *PackSizeRepository) List(ctx context.Context) ([]models.PackSize, error) {
	var packs []models.PackSize
	if err := r.db.WithContext(ctx).Order("size asc").Find(&packs).Error; err != nil {
		return nil, err
	}
	return packs, nil
}

func (r *PackSizeRepository) Create(ctx context.Context, label string, size int) (*models.PackSize, error) {
	pack := models.PackSize{
		Label: label,
		Size:  size,
	}

	if err := r.db.WithContext(ctx).Create(&pack).Error; err != nil {
		return nil, err
	}
	return &pack, nil
}

func (r *PackSizeRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&models.PackSize{}, id)
	if errors.Is(res.Error, gorm.ErrRecordNotFound) {
		return nil
	}
	return res.Error
}

func (r *PackSizeRepository) EnsureDefaultPacks(ctx context.Context) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.PackSize{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	for _, pack := range defaultPackSeeds {
		p := pack
		if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
			return err
		}
	}
	return nil
}
