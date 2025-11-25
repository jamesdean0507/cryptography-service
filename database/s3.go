/*
s3.go
v0.1.0
12/15/23

This file implements the storage interface for S3
*/
package database

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go/aws"
)

// S3Client is an implementation of the Storage interface.
type S3Client struct {
	client *s3.Client
}

// Represents S3 file metadata
type FileInfo struct {
	Key       string
	Timestamp int64
}

// NewS3Client creates a new S3 client with default configuration.
func NewS3Client() (*S3Client, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return nil, err
	}

	return &S3Client{
		client: s3.NewFromConfig(cfg),
	}, nil
}

// UploadFile uploads a file to an S3 bucket.
func (s *S3Client) UploadFile(bucketName, key string, file io.Reader) error {
	_, err := s.client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: &bucketName,
		Key:    &key,
		Body:   file,
	})
	return err
}

// DownloadFile downloads a file from an S3 bucket.
func (s *S3Client) DownloadFile(bucketName, key string) (io.Reader, error) {
	resp, err := s.client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: &bucketName,
		Key:    &key,
	})
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// ListFiles lists the files in an S3 bucket.
func (s *S3Client) ListFiles(bucketName string) ([]string, error) {
	resp, err := s.client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: &bucketName,
	})
	if err != nil {
		return nil, err
	}

	var files []string
	for _, item := range resp.Contents {
		files = append(files, *item.Key)
	}
	return files, nil
}

// Get the most up to date keypair for a given did from s3
func (s *S3Client) DownloadLatestFile(bucketName, did string) (io.Reader, error) {
	// List all files in the bucket
	resp, err := s.client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: &bucketName,
		Prefix: &did, // This filters the results to files that start with the DID
	})
	if err != nil {
		return nil, err
	}

	var latestFile string
	var latestTimestamp int64

	for _, item := range resp.Contents {
		key := *item.Key
		var timestamp int64
		_, err := fmt.Sscanf(key, did+"_&d.ukey", &timestamp)
		if err != nil {
			continue // Skip if the filename format is not as expected
		}

		// Check if this file has the latest timestamp
		if timestamp > latestTimestamp {
			latestTimestamp = timestamp
			latestFile = key
		}
	}

	if latestFile == "" {
		return nil, fmt.Errorf("no files found for DID %s", did)
	}

	// Download the latest file
	return s.DownloadFile(bucketName, latestFile)
}

// ListDIDFiles lists files for a given DID, sorted by timestamp (newest first), with pagination.
func (s *S3Client) ListDIDFiles(bucketName, did string, limit, offset int) ([]FileInfo, error) {
	// List all files in the bucket with the given DID prefix
	resp, err := s.client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: &bucketName,
		Prefix: aws.String(did + "_"),
	})
	if err != nil {
		return nil, err
	}

	var files []FileInfo

	// Filter and parse files
	for _, item := range resp.Contents {
		key := *item.Key
		if strings.HasPrefix(key, did+"_") {
			parts := strings.Split(key, "_")
			if len(parts) < 2 {
				continue // Skip if the filename format is not as expected
			}

			// Extract and parse timestamp
			timestampPart := strings.Split(parts[1], ".")[0]
			timestamp, err := strconv.ParseInt(timestampPart, 10, 64)
			if err != nil {
				continue // Skip if timestamp is invalid
			}

			files = append(files, FileInfo{
				Key:       key,
				Timestamp: timestamp,
			})
		}
	}

	// Sort files by timestamp in descending order
	sort.Slice(files, func(i, j int) bool {
		return files[i].Timestamp > files[j].Timestamp
	})

	// Apply pagination
	start := offset
	end := start + limit
	if start > len(files) {
		return []FileInfo{}, nil
	}
	if end > len(files) {
		end = len(files)
	}

	return files[start:end], nil
}

func (s *S3Client) UpdateDocumentOnS3(bucket string, key string, body []byte) error {
	// Upload the file to S3
	_, err := s.client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   bytes.NewReader(body),
	})
	if err != nil {
		return fmt.Errorf("failed to upload object, %v", err)
	}

	fmt.Printf("Successfully updated document: %s/%s\n", bucket, key)
	return nil
}
