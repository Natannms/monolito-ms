package postgres

import (
	"convert_audio/internal/adapters"
	"convert_audio/internal/domain"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresFileRepository struct {
	db *gorm.DB
}

// NewPostgresFileRepository inicializa a conexão e executa auto-migration.
func NewPostgresFileRepository(dsn string) (adapters.IFileRepository, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar no Postgres: %w", err)
	}

	// Auto-migration do modelo File
	if err := db.AutoMigrate(&domain.File{}); err != nil {
		return nil, fmt.Errorf("falha ao migrar tabelas: %w", err)
	}

	// Garantir default na coluna e backfill de registros legados
	if db.Migrator().HasColumn(&domain.File{}, "status") {
		// Define DEFAULT no banco (para novas inserções)
		_ = db.Exec("ALTER TABLE files ALTER COLUMN status SET DEFAULT 'aguardando processamento'").Error
		// Preenche linhas antigas que ficaram com NULL
		if err := db.Exec("UPDATE files SET status = 'aguardando processamento' WHERE status IS NULL").Error; err != nil {
			return nil, fmt.Errorf("falha ao atualizar status legado: %w", err)
		}
	}

	return &PostgresFileRepository{db: db}, nil
}

func (r *PostgresFileRepository) Create(file *domain.File) error {
	return r.db.Create(file).Error
}

func (r *PostgresFileRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&domain.File{}).
		Where("id = ?", id).
		Update("status", status).Error
}