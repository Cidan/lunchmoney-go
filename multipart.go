package lunchmoney

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
)

// multipartFile describes a single file part in a multipart upload.
type multipartFile struct {
	FieldName   string
	FileName    string
	ContentType string
	Reader      io.Reader
}

func buildMultipart(fields map[string]string, files []multipartFile) (io.Reader, string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			return nil, "", fmt.Errorf("lunchmoney: write multipart field: %w", err)
		}
	}
	for _, f := range files {
		fw, err := mw.CreateFormFile(f.FieldName, f.FileName)
		if err != nil {
			return nil, "", fmt.Errorf("lunchmoney: create multipart file: %w", err)
		}
		if _, err := io.Copy(fw, f.Reader); err != nil {
			return nil, "", fmt.Errorf("lunchmoney: copy multipart file: %w", err)
		}
	}
	if err := mw.Close(); err != nil {
		return nil, "", fmt.Errorf("lunchmoney: close multipart: %w", err)
	}
	return &buf, mw.FormDataContentType(), nil
}
