package responses

import "time"

type S3Object struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
}

type ListObjectsResponse struct {
	Objects               []S3Object `json:"objects"`
	IsTruncated           bool       `json:"is_truncated"`
	NextContinuationToken string     `json:"next_continuation_token,omitempty"`
	Prefix                string     `json:"prefix,omitempty"`
	MaxKeys               int32      `json:"max_keys"`
	Total                 int        `json:"total"`
}
