package dms

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoRepository struct{ collection *mongo.Collection }

func NewMongoRepository(client *mongo.Client, database string) *MongoRepository {
	return &MongoRepository{collection: client.Database(database).Collection("documents")}
}

func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "deleted_at", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "author", Value: 1}}},
		{Keys: bson.D{{Key: "name", Value: 1}}},
	})
	return err
}

func (r *MongoRepository) Create(d Document, v Version) error {
	d.Versions = []Version{v}
	_, err := r.collection.InsertOne(context.Background(), d)
	if mongo.IsDuplicateKeyError(err) {
		return ErrExists
	}
	return err
}

func (r *MongoRepository) Get(id string, includeDeleted bool) (Document, error) {
	filter := bson.M{"_id": id}
	if !includeDeleted {
		filter["$and"] = bson.A{activeDocument()}
	}
	var d Document
	err := r.collection.FindOne(context.Background(), filter).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Document{}, ErrNotFound
	}
	return d, err
}

func (r *MongoRepository) List(f Filter) ([]Document, error) {
	q := bson.M{"$and": bson.A{activeDocument()}}
	if f.Author != "" {
		q["author"] = f.Author
	}
	if f.Name != "" {
		q["name"] = f.Name
	}
	for field, bounds := range map[string][2]*time.Time{"created_at": {f.CreatedFrom, f.CreatedTo}, "updated_at": {f.UpdatedFrom, f.UpdatedTo}} {
		b := bson.M{}
		if bounds[0] != nil {
			b["$gte"] = *bounds[0]
		}
		if bounds[1] != nil {
			b["$lte"] = *bounds[1]
		}
		if len(b) > 0 {
			q[field] = b
		}
	}
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: 1}}).SetLimit(f.Limit).SetSkip(f.Offset)
	cur, err := r.collection.Find(context.Background(), q, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(context.Background())
	var docs []Document
	if err = cur.All(context.Background(), &docs); err != nil {
		return nil, err
	}
	if docs == nil {
		docs = []Document{}
	}
	return docs, nil
}

func (r *MongoRepository) CommitVersion(id string, expected int64, d Document, v Version) error {
	filter := bson.M{"_id": id, "version": expected, "$and": bson.A{activeDocument()}}
	update := bson.M{"$set": bson.M{"author": d.Author, "name": d.Name, "updated_at": d.UpdatedAt, "version": d.Version, "current_binary_key": d.CurrentBinaryKey, "media_type": d.MediaType, "size": d.Size, "binary_uploaded_at": d.BinaryUploadedAt}, "$push": bson.M{"versions": v}}
	res, err := r.collection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return r.classifyMiss(id)
	}
	return nil
}

func (r *MongoRepository) SoftDelete(id string, expected int64, at time.Time) error {
	res, err := r.collection.UpdateOne(context.Background(), bson.M{"_id": id, "version": expected, "$and": bson.A{activeDocument()}}, bson.M{"$set": bson.M{"deleted_at": at}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return r.classifyMiss(id)
	}
	return nil
}

func (r *MongoRepository) classifyMiss(id string) error {
	var doc struct {
		DeletedAt time.Time `bson:"deleted_at"`
	}
	err := r.collection.FindOne(context.Background(), bson.M{"_id": id}, options.FindOne().SetProjection(bson.M{"deleted_at": 1})).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) || (err == nil && !doc.DeletedAt.IsZero()) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	return ErrPrecondition
}

func (r *MongoRepository) PruneCandidates(now time.Time) ([]Document, error) {
	q := bson.M{"$and": bson.A{pruneEligibility(now), pruneAvailable(now)}}
	cur, err := r.collection.Find(context.Background(), q)
	if err != nil {
		return nil, err
	}
	defer cur.Close(context.Background())
	var docs []Document
	if err = cur.All(context.Background(), &docs); err != nil {
		return nil, err
	}
	return docs, nil
}

func (r *MongoRepository) ClaimPrune(id string, version int64, now time.Time) (Document, error) {
	token, err := newID()
	if err != nil {
		return Document{}, err
	}
	filter := bson.M{"$and": bson.A{bson.M{"_id": id, "version": version}, pruneEligibility(now), pruneAvailable(now)}}
	until := now.Add(30 * time.Minute)
	var doc Document
	err = r.collection.FindOneAndUpdate(context.Background(), filter, bson.M{"$set": bson.M{"pruning_until": until, "prune_token": token}}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Document{}, r.classifyMiss(id)
	}
	return doc, err
}

func (r *MongoRepository) DeletePermanently(id string, version int64, token string) error {
	res, err := r.collection.DeleteOne(context.Background(), bson.M{"_id": id, "version": version, "prune_token": token, "pruning_until": bson.M{"$gt": time.Now().UTC()}})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrPrecondition
	}
	return nil
}

func pruneEligibility(now time.Time) bson.M {
	return bson.M{"$or": bson.A{
		bson.M{"deleted_at": bson.M{"$exists": true, "$ne": time.Time{}}},
		bson.M{"$expr": bson.M{"$lte": bson.A{"$binary_uploaded_at", bson.M{"$dateSubtract": bson.M{"startDate": now, "unit": "day", "amount": "$retention_days"}}}}},
	}}
}

func pruneAvailable(now time.Time) bson.M {
	return bson.M{"$or": bson.A{
		bson.M{"pruning_until": bson.M{"$lte": now}},
		bson.M{"pruning_until": bson.M{"$exists": false}},
	}}
}

func activeDocument() bson.M {
	return bson.M{"$and": bson.A{
		bson.M{"$or": bson.A{
			bson.M{"deleted_at": bson.M{"$eq": time.Time{}}},
			bson.M{"deleted_at": bson.M{"$exists": false}},
		}},
		bson.M{"$or": bson.A{
			bson.M{"prune_token": bson.M{"$eq": ""}},
			bson.M{"prune_token": bson.M{"$exists": false}},
		}},
	}}
}
