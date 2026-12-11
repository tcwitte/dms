package dms

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound     = errors.New("document not found")
	ErrPrecondition = errors.New("precondition failed")
	ErrExists       = errors.New("document already exists")
	ErrInvalid      = errors.New("invalid request")
)

type Version struct {
	Number    int64     `json:"version" bson:"number"`
	Author    string    `json:"author" bson:"author"`
	Name      string    `json:"name" bson:"name"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
	BinaryKey string    `json:"-" bson:"binary_key"`
	MediaType string    `json:"media_type" bson:"media_type"`
	Size      int64     `json:"size" bson:"size"`
}

type Document struct {
	ID               string    `json:"id" bson:"_id"`
	Author           string    `json:"author" bson:"author"`
	Name             string    `json:"name" bson:"name"`
	CreatedAt        time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" bson:"updated_at"`
	RetentionDays    int       `json:"retention_days" bson:"retention_days"`
	BinaryUploadedAt time.Time `json:"binary_uploaded_at" bson:"binary_uploaded_at"`
	Version          int64     `json:"version" bson:"version"`
	DeletedAt        time.Time `json:"-" bson:"deleted_at"`
	PruningUntil     time.Time `json:"-" bson:"pruning_until"`
	PruneToken       string    `json:"-" bson:"prune_token"`
	CurrentBinaryKey string    `json:"-" bson:"current_binary_key"`
	MediaType        string    `json:"media_type" bson:"media_type"`
	Size             int64     `json:"size" bson:"size"`
	Versions         []Version `json:"-" bson:"versions"`
}

func (d Document) ETag() string { return fmt.Sprintf(`"%d"`, d.Version) }

type Filter struct {
	Author, Name                                   string
	CreatedFrom, CreatedTo, UpdatedFrom, UpdatedTo *time.Time
	Limit, Offset                                  int64
}

type Binary struct {
	Key, MediaType string
	Size           int64
}

type Repository interface {
	Create(Document, Version) error
	Get(string, bool) (Document, error)
	List(Filter) ([]Document, error)
	CommitVersion(string, int64, Document, Version) error
	SoftDelete(string, int64, time.Time) error
	PruneCandidates(time.Time) ([]Document, error)
	ClaimPrune(string, int64, time.Time) (Document, error)
	DeletePermanently(string, int64, string) error
}

type BlobStore interface {
	Put(string, []byte, string) error
	Get(string) ([]byte, string, error)
	Delete(string) error
}
