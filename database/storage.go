/*
storage.go
v0.1.0
12/15/23

This file defines the interface with your storage providor
*/
package database

import (
	"io"
)

// S3Service defines the interface for our S3 operations.
type Storage interface {
	UploadFile(bucketName, key string, file io.Reader) error
	DownloadFile(bucketName, key string) (io.Reader, error)
	ListFiles(bucketName string) ([]string, error)
	DownloadLatestFile(bucketName, did string) (io.Reader, error)
	ListDIDFiles(bucketName, did string, limit, offset int) ([]FileInfo, error)
	UpdateDocumentOnS3(bucket string, key string, body []byte) error
}
