package model

import (
    "crypto/sha256"
    "encoding/hex"
    "time"
)

// Announcement represents a single government announcement item that can be published elsewhere.
type Announcement struct {
    ID              string    `json:"id"`
    SourceName      string    `json:"source_name"`
    SourceURL       string    `json:"source_url"`
    URL             string    `json:"url"`
    Title           string    `json:"title"`
    ContentHTML     string    `json:"content_html"`
    ContentText     string    `json:"content_text"`
    PublishedAt     time.Time `json:"published_at"`
    DiscoveredAt    time.Time `json:"discovered_at"`
    ContentHash     string    `json:"content_hash"`
}

// ComputeContentHash computes a deterministic hash for deduplication based on URL+Title+PublishedAt.
func (a *Announcement) ComputeContentHash() string {
    hasher := sha256.New()
    hasher.Write([]byte(a.URL))
    hasher.Write([]byte("|"))
    hasher.Write([]byte(a.Title))
    hasher.Write([]byte("|"))
    hasher.Write([]byte(a.PublishedAt.Format(time.RFC3339)))
    sum := hasher.Sum(nil)
    hash := hex.EncodeToString(sum)
    a.ContentHash = hash
    return hash
}