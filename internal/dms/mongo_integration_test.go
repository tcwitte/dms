package dms

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestMongoPruneLeaseFencingAndVisibility(t *testing.T) {
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		t.Skip("set MONGO_TEST_URI to run MongoDB prune lease integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	if err = client.Ping(ctx, nil); err != nil {
		t.Fatal(err)
	}
	database := client.Database("dms_test_" + strings.ReplaceAll(mustID(t), "-", ""))
	defer database.Drop(context.Background())
	repo := &MongoRepository{collection: database.Collection("documents")}
	now := time.Now().UTC()
	doc := Document{
		ID: "prune-lease-test", Author: "author", Name: "name",
		CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: now.Add(-48 * time.Hour),
		RetentionDays: 1, BinaryUploadedAt: now.Add(-48 * time.Hour),
		Version: 1, CurrentBinaryKey: "binary-key", MediaType: "text/plain", Size: 1,
	}
	version := Version{Number: 1, Author: doc.Author, Name: doc.Name, CreatedAt: doc.CreatedAt, UpdatedAt: doc.UpdatedAt, BinaryKey: doc.CurrentBinaryKey, MediaType: doc.MediaType, Size: doc.Size}
	if err = repo.Create(doc, version); err != nil {
		t.Fatal(err)
	}
	candidates, err := repo.PruneCandidates(now)
	if err != nil || len(candidates) != 1 {
		t.Fatalf("prune candidates = %d, err=%v; want one expired document", len(candidates), err)
	}

	first, err := repo.ClaimPrune(doc.ID, doc.Version, now)
	if err != nil {
		t.Fatal(err)
	}
	assertHidden := func() {
		t.Helper()
		if _, getErr := repo.Get(doc.ID, false); !errors.Is(getErr, ErrNotFound) {
			t.Errorf("Get while prune token exists error = %v, want not found", getErr)
		}
		items, listErr := repo.List(Filter{Limit: 10})
		if listErr != nil || len(items) != 0 {
			t.Errorf("List while prune token exists returned %d, err=%v; want none", len(items), listErr)
		}
	}
	assertHidden()
	if _, err = repo.collection.UpdateOne(ctx, bson.M{"_id": doc.ID, "prune_token": first.PruneToken}, bson.M{"$set": bson.M{"pruning_until": time.Now().Add(-time.Second)}}); err != nil {
		t.Fatal(err)
	}
	assertHidden()
	candidates, err = repo.PruneCandidates(time.Now().UTC())
	if err != nil || len(candidates) != 1 {
		t.Fatalf("expired-lease candidates = %d, err=%v; want one", len(candidates), err)
	}
	current, err := repo.ClaimPrune(doc.ID, doc.Version, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if current.PruneToken == first.PruneToken {
		t.Fatal("new claim reused old token")
	}
	if err = repo.DeletePermanently(doc.ID, doc.Version, first.PruneToken); !errors.Is(err, ErrPrecondition) {
		t.Fatalf("stale permanent delete error = %v, want precondition failure", err)
	}
	assertHidden()
	if err = repo.DeletePermanently(doc.ID, doc.Version, current.PruneToken); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Get(doc.ID, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("document remains after valid claim deletion: %v", err)
	}
}

func mustID(t *testing.T) string {
	t.Helper()
	id, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}
