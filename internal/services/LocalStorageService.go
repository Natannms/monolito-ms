package services

import (
	"convert_audio/internal/adapters"
	"convert_audio/internal/domain"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
)

type LocalStorageService struct {
	basePath string
	allowed  map[string]struct{}
	repo     adapters.IFileRepository
	mq       adapters.IRabbitMQAdapter
}

func NewLocalStorageService(basePath string, repo adapters.IFileRepository, mq adapters.IRabbitMQAdapter) adapters.IStorageAdapter {
	allowed := map[string]struct{}{
		".pdf": {}, ".txt": {}, ".docx": {}, ".csv": {}, ".xlsx": {},
		".mp3": {}, ".m4a": {}, ".opus": {},
		".mp4": {},
		".png": {}, ".jpg": {}, ".jpeg": {},
	}
	return &LocalStorageService{basePath: basePath, allowed: allowed, repo: repo, mq: mq}
}

func (s *LocalStorageService) SaveFiles(projectID string, projectName string, files []*multipart.FileHeader) (int, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" || strings.Contains(projectID, "..") || strings.ContainsAny(projectID, `\/`) {
		return 0, domain.ErrInvalidProjectID
	}

	projectName = strings.TrimSpace(projectName)
	if projectName == "" || strings.Contains(projectName, "..") || strings.ContainsAny(projectName, `\/`) {
		return 0, domain.ErrInvalidProjectName
	}

	if len(files) == 0 {
		return 0, domain.ErrNoFilesProvided
	}

	projectDir := filepath.Join(s.basePath, projectID, projectName)
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return 0, err
	}

	saved := 0
	for _, fh := range files {
		name := filepath.Base(fh.Filename)
		ext := strings.ToLower(filepath.Ext(name))
		if _, ok := s.allowed[ext]; !ok {
			return 0, domain.InvalidExtensionError{Filename: name, Ext: ext}
		}

		src, err := fh.Open()
		if err != nil {
			return 0, err
		}

		dstPath := filepath.Join(projectDir, name)
		dst, err := os.Create(dstPath)
		if err != nil {
			_ = src.Close()
			return 0, err
		}

		if _, err := io.Copy(dst, src); err != nil {
			_ = dst.Close()
			_ = src.Close()
			return 0, err
		}

		_ = dst.Close()
		_ = src.Close()

		if s.repo != nil {
			record := &domain.File{
				ProjectID:   projectID,
				ProjectName: projectName,
				FileName:    name,
				FileType:    ext,
				FilePath:    dstPath,
				Status:      domain.StatusPending,
			}
			if err := s.repo.Create(record); err != nil {
				return 0, err
			}
		}

		// Publica no RabbitMQ conforme extensão
		if s.mq != nil {
			if q := queueForExt(ext); q != "" {
				msg := map[string]string{
					"projectId":   projectID,
					"projectName": projectName,
					"fileName":    name,
					"filePath":    dstPath,
					"fileType":    strings.TrimPrefix(ext, "."),
					"status":      "queued",
				}
				body, _ := json.Marshal(msg)
				if err := s.mq.PublishToQueue(q, body); err != nil {
					return 0, err
				}
				fmt.Printf("Publicado em %s: %s\n", q, name)
			} else {
				fmt.Printf("Extensão sem fila mapeada: %s (%s) — não publicado\n", name, ext)
			}
		}

		saved++
	}

	return saved, nil
}

func queueForExt(ext string) string {
	switch ext {
	case ".pdf", ".docx", ".txt":
		return domain.QueueTextDocuments
	case ".csv", ".xlsx":
		return domain.QueueSpreadsheets
	case ".opus", ".m4a":
		return domain.QueueAudioConvert
	case ".mp3", ".mp4":
		return domain.QueueAVReady
	default:
		return ""
	}
}