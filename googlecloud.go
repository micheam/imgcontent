package main

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"

	"cloud.google.com/go/storage"
)

var _ ContentWriter = (*GCPContentRepository)(nil)
var _ ContentWriter = GCPContentRepository{}

type GCPContentRepository struct {
	BucketName string
	Client     *storage.Client
}

// Match the date, time and single filename written by DefaultContentPathTemplate.
var uploadPathPattern = regexp.MustCompile(`^\d{4}/\d{2}/\d{2}/\d{6}\.[^/\r\n]+$`)

func uploadedPath(bucket, rawURL string) (ContentPath, error) {
	if bucket == "" {
		return "", fmt.Errorf("IMGCONTENT_GCS_BUCKET is required")
	}
	escaped, ok := strings.CutPrefix(rawURL, "https://storage.googleapis.com/"+bucket+"/")
	path, err := url.PathUnescape(escaped)
	if !ok || err != nil || !uploadPathPattern.MatchString(path) || (&url.URL{Path: path}).EscapedPath() != escaped {
		return "", fmt.Errorf("expected an upload URL for bucket %q", bucket)
	}
	return ContentPath(path), nil
}

func (g GCPContentRepository) Remove(ctx context.Context, path ContentPath) error {
	return g.Client.Bucket(g.BucketName).Object(string(path)).Delete(ctx)
}

func (g GCPContentRepository) Write(ctx context.Context, file io.Reader, path ContentPath) (url url.URL, err error) {

	bucket := g.Client.Bucket(g.BucketName)
	wc := bucket.Object(string(path)).NewWriter(ctx)
	if _, err = io.Copy(wc, file); err != nil {
		return
	}
	if err = wc.Close(); err != nil {
		return
	}

	url.Scheme = "https"
	url.Host = "storage.googleapis.com"
	url.Path = g.BucketName + "/" + string(path)

	return url, nil
}
