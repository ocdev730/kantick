package service

import (
	"encoding/base64"
	"fmt"
	"strings"

	"task-todo/internal/apperr"
	"task-todo/internal/attachments"
)

// SaveAttachment validates and stores an optimized image, returning the
// public /attachments/<hash>.<ext> URL to reference from task HTML.
func (s *Service) SaveAttachment(dataBase64 string) (string, error) {
	dataBase64 = strings.TrimSpace(dataBase64)
	if idx := strings.Index(dataBase64, ","); strings.HasPrefix(dataBase64, "data:") && idx >= 0 {
		dataBase64 = dataBase64[idx+1:]
	}
	// Reject oversized payloads before decoding so a huge input cannot force a
	// large allocation just to be discarded later by attachments.Save.
	if len(dataBase64) > base64.StdEncoding.EncodedLen(attachments.MaxBytes)+1024 {
		return "", attachments.ErrTooLarge
	}
	data, err := base64.StdEncoding.DecodeString(dataBase64)
	if err != nil {
		return "", apperr.New(apperr.CodeImageDataInvalid, "invalid image data: %v", err)
	}
	return attachments.Save(data)
}

// CleanupAttachments removes stored images no longer referenced by any task
// description or audit-log entry.
func (s *Service) CleanupAttachments() error {
	values, err := s.db.AllRichText()
	if err != nil {
		return fmt.Errorf("query rich text: %w", err)
	}
	return attachments.Cleanup(attachments.ReferencedNames(values))
}
