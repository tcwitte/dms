package dms

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Service struct {
	Repo   Repository
	Blobs  BlobStore
	Now    func() time.Time
	Logger *slog.Logger
}

func (s *Service) logExternal(operation string) {
	if s.Logger != nil {
		s.Logger.Info("external storage call", "operation", operation)
	}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b[:4]) + "-" + hex.EncodeToString(b[4:6]) + "-" + hex.EncodeToString(b[6:8]) + "-" + hex.EncodeToString(b[8:10]) + "-" + hex.EncodeToString(b[10:]), nil
}

func (s *Service) Create(author, name string, retentionDays int, data []byte, mediaType string) (Document, error) {
	author, name = strings.TrimSpace(author), strings.TrimSpace(name)
	if author == "" || name == "" || retentionDays <= 0 || len(data) == 0 {
		return Document{}, ErrInvalid
	}
	id, err := newID()
	if err != nil {
		return Document{}, err
	}
	now, key := s.now(), id+"/1"
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	s.logExternal("object_store.put")
	if err = s.Blobs.Put(key, data, mediaType); err != nil {
		return Document{}, err
	}
	d := Document{ID: id, Author: author, Name: name, CreatedAt: now, UpdatedAt: now, RetentionDays: retentionDays, BinaryUploadedAt: now, Version: 1, CurrentBinaryKey: key, MediaType: mediaType, Size: int64(len(data))}
	v := Version{Number: 1, Author: author, Name: name, CreatedAt: now, UpdatedAt: now, BinaryKey: key, MediaType: mediaType, Size: int64(len(data))}
	s.logExternal("mongo.create")
	if err = s.Repo.Create(d, v); err != nil {
		s.logExternal("object_store.delete_orphan")
		if cleanupErr := s.Blobs.Delete(key); cleanupErr != nil {
			return Document{}, fmt.Errorf("document creation failed (%v) and orphan cleanup failed: %w", err, cleanupErr)
		}
		return Document{}, err
	}
	return d, nil
}

func (s *Service) Get(id string) (Document, error) {
	s.logExternal("mongo.get")
	return s.Repo.Get(id, false)
}
func (s *Service) GetVersion(id string, n int64) (Version, error) {
	s.logExternal("mongo.get_version")
	d, err := s.Repo.Get(id, false)
	if err != nil {
		return Version{}, err
	}
	for _, v := range d.Versions {
		if v.Number == n {
			return v, nil
		}
	}
	return Version{}, ErrNotFound
}
func (s *Service) List(f Filter) ([]Document, error) {
	s.logExternal("mongo.list")
	return s.Repo.List(f)
}

func (s *Service) UpdateMetadata(id string, expected int64, field, value string) (Document, error) {
	if (field != "author" && field != "name") || strings.TrimSpace(value) == "" {
		return Document{}, ErrInvalid
	}
	s.logExternal("mongo.get_for_update")
	d, err := s.Repo.Get(id, false)
	if err != nil {
		return Document{}, err
	}
	if d.Version != expected {
		return Document{}, ErrPrecondition
	}
	now := s.now()
	v := Version{Number: d.Version + 1, Author: d.Author, Name: d.Name, CreatedAt: d.CreatedAt, UpdatedAt: now, BinaryKey: d.CurrentBinaryKey, MediaType: d.MediaType, Size: d.Size}
	if field == "author" {
		v.Author = strings.TrimSpace(value)
	} else {
		v.Name = strings.TrimSpace(value)
	}
	updated := d
	updated.Author, updated.Name, updated.UpdatedAt, updated.Version = v.Author, v.Name, now, v.Number
	s.logExternal("mongo.commit_revision")
	if err = s.Repo.CommitVersion(id, expected, updated, v); err != nil {
		return Document{}, err
	}
	return updated, nil
}

func (s *Service) UpdateBinary(id string, expected int64, data []byte, mediaType string) (Document, error) {
	if len(data) == 0 {
		return Document{}, ErrInvalid
	}
	s.logExternal("mongo.get_for_update")
	d, err := s.Repo.Get(id, false)
	if err != nil {
		return Document{}, err
	}
	if d.Version != expected {
		return Document{}, ErrPrecondition
	}
	now, n := s.now(), d.Version+1
	uploadID, err := newID()
	if err != nil {
		return Document{}, err
	}
	key := fmt.Sprintf("%s/%d/%s", id, n, uploadID)
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	s.logExternal("object_store.put")
	if err = s.Blobs.Put(key, data, mediaType); err != nil {
		return Document{}, err
	}
	v := Version{Number: n, Author: d.Author, Name: d.Name, CreatedAt: d.CreatedAt, UpdatedAt: now, BinaryKey: key, MediaType: mediaType, Size: int64(len(data))}
	updated := d
	updated.Version, updated.UpdatedAt, updated.BinaryUploadedAt = n, now, now
	updated.CurrentBinaryKey, updated.MediaType, updated.Size = key, mediaType, int64(len(data))
	s.logExternal("mongo.commit_revision")
	if err = s.Repo.CommitVersion(id, expected, updated, v); err != nil {
		s.logExternal("object_store.delete_orphan")
		if cleanupErr := s.Blobs.Delete(key); cleanupErr != nil {
			return Document{}, fmt.Errorf("revision commit failed (%v) and orphan cleanup failed: %w", err, cleanupErr)
		}
		return Document{}, err
	}
	return updated, nil
}

func (s *Service) Binary(id string, version int64) ([]byte, string, error) {
	s.logExternal("mongo.get_binary")
	d, err := s.Repo.Get(id, false)
	if err != nil {
		return nil, "", err
	}
	key, media := d.CurrentBinaryKey, d.MediaType
	if version > 0 {
		found := false
		for _, v := range d.Versions {
			if v.Number == version {
				key, media, found = v.BinaryKey, v.MediaType, true
				break
			}
		}
		if !found {
			return nil, "", ErrNotFound
		}
	}
	s.logExternal("object_store.get")
	data, _, err := s.Blobs.Get(key)
	if err != nil {
		return nil, "", err
	}
	return data, media, nil
}

func (s *Service) Delete(id string, expected int64) error {
	s.logExternal("mongo.get_for_delete")
	d, err := s.Repo.Get(id, false)
	if err != nil {
		return err
	}
	if d.Version != expected {
		return ErrPrecondition
	}
	s.logExternal("mongo.soft_delete")
	return s.Repo.SoftDelete(id, expected, s.now())
}

func (s *Service) Prune() error {
	now := s.now()
	s.logExternal("mongo.find_prune_candidates")
	docs, err := s.Repo.PruneCandidates(now)
	if err != nil {
		return err
	}
	var failures []string
	for _, d := range docs {
		s.logExternal("mongo.claim_prune")
		claimed, claimErr := s.Repo.ClaimPrune(d.ID, d.Version, now)
		if errors.Is(claimErr, ErrNotFound) || errors.Is(claimErr, ErrPrecondition) {
			continue
		}
		if claimErr != nil {
			failures = append(failures, d.ID+": "+claimErr.Error())
			continue
		}
		keys := map[string]bool{}
		for _, v := range claimed.Versions {
			keys[v.BinaryKey] = true
		}
		docFailed := false
		for key := range keys {
			if key != "" {
				s.logExternal("object_store.delete_pruned_object")
				if e := s.Blobs.Delete(key); e != nil {
					failures = append(failures, key+": "+e.Error())
					docFailed = true
				}
			}
		}
		if !docFailed {
			s.logExternal("mongo.delete_pruned_document")
			if e := s.Repo.DeletePermanently(d.ID, claimed.Version, claimed.PruneToken); e != nil {
				failures = append(failures, d.ID+": "+e.Error())
			}
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("prune incomplete: %s", strings.Join(failures, "; "))
	}
	return nil
}

func ParseIfMatch(r *http.Request) (int64, error) {
	tag := strings.TrimSpace(r.Header.Get("If-Match"))
	if len(tag) < 3 || tag[0] != '"' || tag[len(tag)-1] != '"' {
		return 0, ErrPrecondition
	}
	n, err := strconv.ParseInt(tag[1:len(tag)-1], 10, 64)
	if err != nil || n <= 0 {
		return 0, ErrPrecondition
	}
	return n, nil
}
