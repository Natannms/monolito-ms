package adapters

import "mime/multipart"

// IStorageAdapter define o contrato para serviços de armazenamento (Local, S3, etc).
type IStorageAdapter interface {
	SaveFiles(projectID string, projectName string, files []*multipart.FileHeader) (int, error)
}