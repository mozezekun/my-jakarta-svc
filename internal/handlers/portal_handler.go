package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PortalHandler struct {
	stories      *mongo.Collection
	destinations *mongo.Collection
}

func NewPortalHandler(db *mongo.Database) *PortalHandler {
	return &PortalHandler{
		stories:      db.Collection("stories"),
		destinations: db.Collection("destinations"),
	}
}

func (h *PortalHandler) GetStories(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	filter := bson.D{}
	if cat := r.URL.Query().Get("category"); cat != "" {
		filter = bson.D{{Key: "category", Value: cat}}
	}

	opts := options.Find().SetSort(bson.D{{Key: "date", Value: -1}})
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.ParseInt(limitStr, 10, 64); err == nil && limit > 0 {
			opts.SetLimit(limit)
		}
	}

	cursor, err := h.stories.Find(ctx, filter, opts)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		http.Error(w, "decode error", http.StatusInternalServerError)
		return
	}
	sanitiseIDs(results)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	json.NewEncoder(w).Encode(results)
}

func (h *PortalHandler) GetDestinations(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	cursor, err := h.destinations.Find(ctx, bson.D{})
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		http.Error(w, "decode error", http.StatusInternalServerError)
		return
	}
	sanitiseIDs(results)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	json.NewEncoder(w).Encode(results)
}

// sanitiseIDs promotes _id → id (hex string) and removes the _id field.
func sanitiseIDs(docs []bson.M) {
	for _, doc := range docs {
		if raw, ok := doc["_id"]; ok {
			if oid, ok := raw.(bson.ObjectID); ok {
				doc["id"] = oid.Hex()
			}
			delete(doc, "_id")
		}
	}
}
