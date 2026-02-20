package storage

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	UploadFile(file *multipart.FileHeader, folder string, userID uuid.UUID, documentType string) (string, error)
	DeleteFile(uploadID string) error
	GetFile(uploadID string) (*Upload, error)
}

type service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Service {
	return &service{db: db}
}

func (s *service) UploadFile(file *multipart.FileHeader, folder string, userID uuid.UUID, documentType string) (string, error) {
	// Validate file type
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".pdf":  "application/pdf",
	}

	fileType, ok := allowedExts[ext]
	if !ok {
		return "", fmt.Errorf("invalid file type. allowed: jpg, jpeg, png, pdf")
	}

	// Validate file size (max 5MB)
	if file.Size > 5*1024*1024 {
		return "", fmt.Errorf("file too large. max size: 5MB")
	}

	// Open uploaded file
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// Read file data
	fileData, err := io.ReadAll(src)
	if err != nil {
		return "", err
	}

	// Create upload record
	upload := &Upload{
		UserID:       userID,
		FileName:     file.Filename,
		FileType:     fileType,
		FileSize:     file.Size,
		FileData:     fileData,
		DocumentType: documentType,
	}

	// Save to database
	if err := s.db.Create(upload).Error; err != nil {
		return "", err
	}

	// Return upload ID as URL
	return upload.ID.String(), nil
}

func (s *service) DeleteFile(uploadID string) error {
	id, err := uuid.Parse(uploadID)
	if err != nil {
		return errors.New("invalid upload id")
	}

	return s.db.Delete(&Upload{}, "id = ?", id).Error
}

func (s *service) GetFile(uploadID string) (*Upload, error) {
	id, err := uuid.Parse(uploadID)
	if err != nil {
		return nil, errors.New("invalid upload id")
	}

	var upload Upload
	if err := s.db.First(&upload, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("file not found")
		}
		return nil, err
	}

	return &upload, nil
}

