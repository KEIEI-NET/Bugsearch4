package repository

import (
	"fmt"

	"bugsearch4/internal/core"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(dsn string) (*Repository, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &Repository{db: db}, nil
}

func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(
		&core.AnalysisRun{},
		&core.File{},
		&core.Issue{},
		&core.Dependency{},
	)
}

func (r *Repository) SaveRun(run *core.AnalysisRun) error {
	return r.db.Create(run).Error
}

func (r *Repository) GetRun(id uint) (*core.AnalysisRun, error) {
	var run core.AnalysisRun
	err := r.db.Preload("Files").Preload("Issues").First(&run, id).Error
	if err != nil {
		return nil, err
	}
	return &run, nil
}
