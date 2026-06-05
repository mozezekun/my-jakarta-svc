package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type LandmarkHandler struct {
	col *mongo.Collection
}

func NewLandmarkHandler(db *mongo.Database) *LandmarkHandler {
	return &LandmarkHandler{col: db.Collection("landmarks")}
}

// GetLandmarksGeoJSON returns the landmarks for a region as a GeoJSON FeatureCollection.
func (h *LandmarkHandler) GetLandmarksGeoJSON(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	region := r.URL.Query().Get("region")
	if region == "" {
		region = "jakarta"
	}

	cursor, err := h.col.Find(ctx, bson.D{{Key: "region", Value: region}})
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	type feature struct {
		Type       string         `json:"type"`
		Properties map[string]any `json:"properties"`
		Geometry   map[string]any `json:"geometry"`
	}

	var features []feature
	for cursor.Next(ctx) {
		var doc bson.M
		if err := cursor.Decode(&doc); err != nil {
			continue
		}

		coords, _ := doc["coordinates"].(bson.A)
		if len(coords) != 2 {
			continue
		}

		id := ""
		if docID, ok := doc["id"].(string); ok && docID != "" {
			id = docID
		} else if oid, ok := doc["_id"].(bson.ObjectID); ok {
			id = oid.Hex()
		}

		props := map[string]any{
			"id":            id,
			"name":          doc["name"],
			"category":      doc["category"],
			"city":          doc["city"],
			"description":   doc["description"],
			"opening_hours": doc["opening_hours"],
			"ticket_price":  doc["ticket_price"],
			"rating":        doc["rating"],
			"reviews_count": doc["reviews_count"],
			"tags":          doc["tags"],
			"image_url":     doc["image_url"],
			"tips":          doc["tips"],
			"website":       doc["website"],
		}

		features = append(features, feature{
			Type:       "Feature",
			Properties: props,
			Geometry: map[string]any{
				"type":        "Point",
				"coordinates": []any{coords[0], coords[1]},
			},
		})
	}

	if features == nil {
		features = []feature{}
	}

	fc := map[string]any{
		"type":     "FeatureCollection",
		"features": features,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	json.NewEncoder(w).Encode(fc)
}
