package domain

import "time"

const (
	StatusPending   = "aguardando processamento"
	StatusProcessed = "processado"
	StatusError     = "erro ao processar"
)

// File representa um arquivo salvo, mapeado via GORM.
type File struct {
	ID          uint      `gorm:"primaryKey"`
	ProjectID   string    `gorm:"index;size:100;not null"`
	ProjectName string    `gorm:"size:255;not null"`
	FileName    string    `gorm:"size:255;not null"`
	FileType    string    `gorm:"size:20;not null"`
	FilePath    string    `gorm:"size:500;not null"`
	Status      string    `gorm:"size:50;not null;index;default:'aguardando processamento'"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}