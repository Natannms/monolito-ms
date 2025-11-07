package adapters

import "convert_audio/internal/domain"

type IFileRepository interface {
	Create(file *domain.File) error
	UpdateStatus(id uint, status string) error
}