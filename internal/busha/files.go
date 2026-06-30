package busha

import (
	"context"
	"net/http"
)

type FilesClient struct{ c *Client }

type FileUploadInput struct {
	Category string `json:"category"` // generic
	FileType string `json:"file_type"`
	FileName string `json:"file_name"`
}

type FileUpload struct {
	ID          string `json:"id,omitempty"`
	UploadURL   string `json:"upload_url"`
	DownloadURL string `json:"download_url,omitempty"`
	Expires     string `json:"expires,omitempty"`
}

func (s *FilesClient) GeneratePresignedUpload(ctx context.Context, in FileUploadInput, opts ...RequestOption) (*FileUpload, error) {
	return do[FileUpload](ctx, s.c, http.MethodPost, "/v1/files", in, nil, opts...)
}
