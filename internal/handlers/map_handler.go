package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type MapHandler struct {
	dataDir string
	mu      sync.RWMutex
	cache   map[string][]byte
}

func NewMapHandler(dataDir string) *MapHandler {
	return &MapHandler{
		dataDir: dataDir,
		cache:   make(map[string][]byte),
	}
}

func (h *MapHandler) load(key string) ([]byte, error) {
	h.mu.RLock()
	if data, ok := h.cache[key]; ok {
		h.mu.RUnlock()
		return data, nil
	}
	h.mu.RUnlock()

	data, err := os.ReadFile(filepath.Join(h.dataDir, key+".geojson"))
	if err != nil {
		return nil, err
	}
	if !json.Valid(data) {
		return nil, fmt.Errorf("invalid GeoJSON in %s", key)
	}

	h.mu.Lock()
	h.cache[key] = data
	h.mu.Unlock()
	return data, nil
}

func (h *MapHandler) serveRegionFile(w http.ResponseWriter, r *http.Request, suffix string) {
	region := r.URL.Query().Get("region")
	if region == "" {
		region = "jakarta"
	}

	key := region + "_" + suffix
	data, err := h.load(key)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, fmt.Sprintf("region %q not found", region), http.StatusNotFound)
			return
		}
		http.Error(w, "failed to load data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(data)
}

func (h *MapHandler) GetBoundaries(w http.ResponseWriter, r *http.Request) {
	h.serveRegionFile(w, r, "boundary")
}

func (h *MapHandler) GetLandmarks(w http.ResponseWriter, r *http.Request) {
	h.serveRegionFile(w, r, "landmarks")
}
