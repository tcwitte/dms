package dms

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type memoryRepo struct{ docs map[string]Document }

func newMemoryRepo() *memoryRepo { return &memoryRepo{docs: map[string]Document{}} }
func (m *memoryRepo) Create(d Document, v Version) error {
	if _, ok := m.docs[d.ID]; ok {
		return ErrExists
	}
	d.Versions = []Version{v}
	m.docs[d.ID] = d
	return nil
}
func (m *memoryRepo) Get(id string, includeDeleted bool) (Document, error) {
	d, ok := m.docs[id]
	if !ok || (!includeDeleted && (!d.DeletedAt.IsZero() || d.PruneToken != "")) {
		return Document{}, ErrNotFound
	}
	return d, nil
}
func (m *memoryRepo) List(_ Filter) ([]Document, error) {
	var out []Document
	for _, d := range m.docs {
		if d.DeletedAt.IsZero() && d.PruneToken == "" {
			out = append(out, d)
		}
	}
	return out, nil
}
func (m *memoryRepo) CommitVersion(id string, expected int64, d Document, v Version) error {
	old, err := m.Get(id, false)
	if err != nil {
		return err
	}
	if old.Version != expected {
		return ErrPrecondition
	}
	d.Versions = append(old.Versions, v)
	m.docs[id] = d
	return nil
}
func (m *memoryRepo) SoftDelete(id string, expected int64, at time.Time) error {
	d, err := m.Get(id, false)
	if err != nil {
		return err
	}
	if d.Version != expected {
		return ErrPrecondition
	}
	d.DeletedAt = at
	m.docs[id] = d
	return nil
}
func (m *memoryRepo) PruneCandidates(now time.Time) ([]Document, error) {
	var out []Document
	for _, d := range m.docs {
		if (pruneEligible(d, now)) && !d.PruningUntil.After(now) {
			out = append(out, d)
		}
	}
	return out, nil
}
func (m *memoryRepo) ClaimPrune(id string, version int64, now time.Time) (Document, error) {
	d, err := m.Get(id, true)
	if err != nil {
		return Document{}, err
	}
	if d.Version != version {
		return Document{}, ErrPrecondition
	}
	if !pruneEligible(d, now) || d.PruningUntil.After(now) {
		return Document{}, ErrPrecondition
	}
	d.PruneToken, err = newID()
	if err != nil {
		return Document{}, err
	}
	d.PruningUntil = now.Add(30 * time.Minute)
	m.docs[id] = d
	return d, nil
}
func (m *memoryRepo) DeletePermanently(id string, version int64, token string) error {
	d, ok := m.docs[id]
	if !ok {
		return ErrNotFound
	}
	if d.Version != version || d.PruneToken != token || !d.PruningUntil.After(time.Now()) {
		return ErrPrecondition
	}
	delete(m.docs, id)
	return nil
}

func pruneEligible(d Document, now time.Time) bool {
	if !d.DeletedAt.IsZero() {
		return true
	}
	expiry := d.BinaryUploadedAt.Add(time.Duration(d.RetentionDays) * 24 * time.Hour)
	return !expiry.After(now)
}

type memoryBlobs struct{ values map[string][]byte }

func newMemoryBlobs() *memoryBlobs { return &memoryBlobs{values: map[string][]byte{}} }
func (m *memoryBlobs) Put(k string, b []byte, _ string) error {
	m.values[k] = append([]byte(nil), b...)
	return nil
}
func (m *memoryBlobs) Get(k string) ([]byte, string, error) {
	b, ok := m.values[k]
	if !ok {
		return nil, "", ErrNotFound
	}
	return append([]byte(nil), b...), "application/octet-stream", nil
}
func (m *memoryBlobs) Delete(k string) error { delete(m.values, k); return nil }

type failOnceAfterOneDelete struct {
	*memoryBlobs
	successfulDeletes int
	failed            bool
}

func (b *failOnceAfterOneDelete) Delete(key string) error {
	if !b.failed && b.successfulDeletes == 1 {
		b.failed = true
		return errors.New("injected object-store delete failure")
	}
	if err := b.memoryBlobs.Delete(key); err != nil {
		return err
	}
	b.successfulDeletes++
	return nil
}

func TestRevisionHistoryAndRetentionClock(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repo, blobs := newMemoryRepo(), newMemoryBlobs()
	s := &Service{Repo: repo, Blobs: blobs, Now: func() time.Time { return now }}
	d, err := s.Create("author", "name", 30, []byte("one"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if d.Version != 1 {
		t.Fatalf("initial version = %d", d.Version)
	}
	originalUpload := d.BinaryUploadedAt
	now = now.Add(24 * time.Hour)
	d, err = s.UpdateMetadata(d.ID, 1, "author", "changed")
	if err != nil {
		t.Fatal(err)
	}
	if d.Version != 2 || d.Author != "changed" {
		t.Fatalf("metadata update = %#v", d)
	}
	if !d.BinaryUploadedAt.Equal(originalUpload) {
		t.Fatal("metadata update reset binary retention clock")
	}
	now = now.Add(24 * time.Hour)
	d, err = s.UpdateBinary(d.ID, 2, []byte("two"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if d.Version != 3 || !d.BinaryUploadedAt.Equal(now) {
		t.Fatal("binary update did not advance revision and retention clock")
	}
	old, media, err := s.Binary(d.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if string(old) != "one" || media != "text/plain" {
		t.Fatalf("old revision = %q, %q", old, media)
	}
	versions, err := s.GetVersion(d.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	firstVersion, err := s.GetVersion(d.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if versions.Author != "changed" || versions.BinaryKey != firstVersion.BinaryKey {
		t.Fatal("metadata revision did not preserve metadata snapshot and binary")
	}
	if _, err = s.UpdateMetadata(d.ID, 1, "name", "stale"); !errors.Is(err, ErrPrecondition) {
		t.Fatalf("stale update error = %v", err)
	}
}

func TestSoftDeleteHidesDocument(t *testing.T) {
	s := &Service{Repo: newMemoryRepo(), Blobs: newMemoryBlobs()}
	d, err := s.Create("a", "n", 1, []byte("body"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Delete(d.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get(d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("read after delete error = %v", err)
	}
	if err = s.Delete(d.ID, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("repeat delete error = %v", err)
	}
}

func TestPruneDeletesObjectsAndMetadata(t *testing.T) {
	repo, blobs := newMemoryRepo(), newMemoryBlobs()
	now := time.Now().UTC()
	s := &Service{Repo: repo, Blobs: blobs, Now: func() time.Time { return now }}
	d, err := s.Create("a", "n", 1, []byte("body"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(24*time.Hour - time.Nanosecond)
	if err = s.Prune(); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Get(d.ID, true); err != nil {
		t.Fatal("document was pruned before expiry:", err)
	}
	now = now.Add(time.Nanosecond)
	if err = s.Prune(); err != nil {
		t.Fatal(err)
	}
	if _, ok := blobs.values[d.CurrentBinaryKey]; ok {
		t.Fatal("binary remains after prune")
	}
	if _, err = repo.Get(d.ID, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("document remains after prune: %v", err)
	}
}

func TestPartialPruneKeepsDocumentHiddenUntilRetryCompletes(t *testing.T) {
	now := time.Now().UTC()
	repo := newMemoryRepo()
	blobs := &failOnceAfterOneDelete{memoryBlobs: newMemoryBlobs()}
	s := &Service{Repo: repo, Blobs: blobs, Now: func() time.Time { return now }}
	d, err := s.Create("a", "n", 1, []byte("first binary"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	d, err = s.UpdateBinary(d.ID, d.Version, []byte("second binary"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if len(blobs.values) != 2 {
		t.Fatalf("stored binary objects = %d, want two versions", len(blobs.values))
	}
	now = now.Add(24 * time.Hour)
	if err = s.Prune(); err == nil {
		t.Fatal("expected injected partial object-store deletion failure")
	}
	if blobs.successfulDeletes != 1 || len(blobs.values) != 1 {
		t.Fatalf("partial deletion state: successes=%d, objects=%d; want one each", blobs.successfulDeletes, len(blobs.values))
	}
	claimed, err := repo.Get(d.ID, true)
	if err != nil || claimed.PruneToken == "" {
		t.Fatalf("failed prune did not retain its claim token: token=%q err=%v", claimed.PruneToken, err)
	}
	if _, err = s.Get(d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("partially pruned document visible via Get: %v", err)
	}
	listed, err := s.List(Filter{})
	if err != nil || len(listed) != 0 {
		t.Fatalf("partially pruned document list result: %d items, err=%v", len(listed), err)
	}
	now = claimed.PruningUntil.Add(time.Nanosecond)
	if _, err = s.Get(d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("document visible after claim expiry: %v", err)
	}
	if err = s.Prune(); err != nil {
		t.Fatalf("retrying prune: %v", err)
	}
	if len(blobs.values) != 0 {
		t.Fatalf("retry left %d binary objects", len(blobs.values))
	}
	if _, err = repo.Get(d.ID, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("document remains after successful retry: %v", err)
	}
}

func TestSoftDeletedDocumentIsImmediatelyPruneEligible(t *testing.T) {
	now := time.Now().UTC()
	repo, blobs := newMemoryRepo(), newMemoryBlobs()
	s := &Service{Repo: repo, Blobs: blobs, Now: func() time.Time { return now }}
	d, err := s.Create("a", "n", 100, []byte("body"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Delete(d.ID, d.Version); err != nil {
		t.Fatal(err)
	}
	if err = s.Prune(); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Get(d.ID, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("soft-deleted document was not pruned: %v", err)
	}
}

func TestPruneTokenKeepsDocumentHiddenAfterLeaseExpiry(t *testing.T) {
	now := time.Now().UTC()
	repo := newMemoryRepo()
	s := &Service{Repo: repo, Blobs: newMemoryBlobs(), Now: func() time.Time { return now }}
	d, err := s.Create("a", "n", 1, []byte("body"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(24 * time.Hour)
	claim, err := repo.ClaimPrune(d.ID, d.Version, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get(d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("document visible while prune lease active: %v", err)
	}
	listed, err := repo.List(Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 0 {
		t.Fatal("document listed while prune lease active")
	}
	now = claim.PruningUntil.Add(time.Nanosecond)
	if _, err = s.Get(d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("document became visible after lease expiry: %v", err)
	}
	listed, err = repo.List(Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 0 {
		t.Fatal("document listed after lease expiry")
	}
	candidates, err := repo.PruneCandidates(now)
	if err != nil || len(candidates) != 1 {
		t.Fatalf("expired claim candidates = %d, err=%v; want one", len(candidates), err)
	}
	retry, err := repo.ClaimPrune(d.ID, d.Version, now)
	if err != nil {
		t.Fatal(err)
	}
	if retry.PruneToken == claim.PruneToken {
		t.Fatal("retry did not replace the expired claim token")
	}
	if err = repo.DeletePermanently(d.ID, d.Version, retry.PruneToken); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Get(d.ID, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("document remains after successful retry: %v", err)
	}
}

func TestExpiredPruneWorkerCannotReleaseOrDeleteNewClaim(t *testing.T) {
	now := time.Now().UTC()
	repo := newMemoryRepo()
	d := Document{ID: "doc", Version: 1, DeletedAt: now}
	repo.docs[d.ID] = d
	old, err := repo.ClaimPrune(d.ID, d.Version, now)
	if err != nil {
		t.Fatal(err)
	}
	now = old.PruningUntil.Add(time.Nanosecond)
	current, err := repo.ClaimPrune(d.ID, d.Version, now)
	if err != nil {
		t.Fatal(err)
	}
	if current.PruneToken == old.PruneToken {
		t.Fatal("reclaimed lease reused the old claim token")
	}
	if err = repo.DeletePermanently(d.ID, d.Version, old.PruneToken); !errors.Is(err, ErrPrecondition) {
		t.Fatalf("old worker deletion error = %v, want precondition failure", err)
	}
	if _, err = repo.Get(d.ID, false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("document became visible under newer claim: %v", err)
	}
	stored, err := repo.Get(d.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if stored.PruneToken != current.PruneToken {
		t.Fatal("old worker modified the newer prune claim")
	}
}

type racingRepo struct {
	*memoryRepo
	mu       sync.Mutex
	reads    atomic.Int32
	bothRead chan struct{}
}

func (r *racingRepo) Get(id string, includeDeleted bool) (Document, error) {
	d, err := r.memoryRepo.Get(id, includeDeleted)
	if !includeDeleted {
		readCount := r.reads.Add(1)
		if readCount <= 2 {
			if readCount == 2 {
				close(r.bothRead)
			}
			<-r.bothRead
		}
	}
	return d, err
}

func (r *racingRepo) CommitVersion(id string, expected int64, d Document, v Version) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	old, err := r.memoryRepo.Get(id, false)
	if err != nil {
		return err
	}
	if old.Version != expected {
		return ErrPrecondition
	}
	d.Versions = append(old.Versions, v)
	r.memoryRepo.docs[id] = d
	return nil
}

type synchronizedBlobs struct {
	mu     sync.Mutex
	values map[string][]byte
}

func (b *synchronizedBlobs) Put(key string, data []byte, _ string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.values[key] = append([]byte(nil), data...)
	return nil
}
func (b *synchronizedBlobs) Get(key string) ([]byte, string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	data, ok := b.values[key]
	if !ok {
		return nil, "", ErrNotFound
	}
	return append([]byte(nil), data...), "application/octet-stream", nil
}
func (b *synchronizedBlobs) Delete(key string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.values, key)
	return nil
}

func TestConcurrentBinaryUploadsUseDistinctCleanupKeys(t *testing.T) {
	repo := &racingRepo{memoryRepo: newMemoryRepo(), bothRead: make(chan struct{})}
	blobs := &synchronizedBlobs{values: map[string][]byte{}}
	s := &Service{Repo: repo, Blobs: blobs}
	d, err := s.Create("author", "name", 10, []byte("initial"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, body := range []string{"first", "second"} {
		wg.Add(1)
		go func(data string) {
			defer wg.Done()
			_, updateErr := s.UpdateBinary(d.ID, 1, []byte(data), "text/plain")
			errs <- updateErr
		}(body)
	}
	wg.Wait()
	close(errs)
	successes, stale := 0, 0
	for updateErr := range errs {
		switch {
		case updateErr == nil:
			successes++
		case errors.Is(updateErr, ErrPrecondition):
			stale++
		default:
			t.Fatalf("unexpected update error: %v", updateErr)
		}
	}
	if successes != 1 || stale != 1 {
		t.Fatalf("successful/stale updates = %d/%d, want 1/1", successes, stale)
	}
	current, err := repo.memoryRepo.Get(d.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if current.Version != 2 || len(current.Versions) != 2 {
		t.Fatalf("stored document revision state = version %d with %d versions", current.Version, len(current.Versions))
	}
	blobs.mu.Lock()
	defer blobs.mu.Unlock()
	if len(blobs.values) != 2 {
		t.Fatalf("retained object keys = %d, want initial and committed binary only", len(blobs.values))
	}
}
