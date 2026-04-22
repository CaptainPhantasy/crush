package filetracker

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"sync"
	"time"
)

// CacheEntry holds cached file content and metadata.
type CacheEntry struct {
	Path        string
	ContentHash string
	Content     string
	LastAccess  time.Time
	AccessCount int
}

// ContentCache provides an in-memory LRU content cache keyed by sessionID+path.
// It eliminates redundant file reads by storing recently-viewed file content
// and detecting staleness via SHA-256 content hashing.
type ContentCache struct {
	mu      sync.RWMutex
	entries map[string]*CacheEntry // key: "sessionID\x00path"
	maxSize int
}

// NewContentCache creates a new cache with the given maximum entry count.
func NewContentCache(maxSize int) *ContentCache {
	if maxSize <= 0 {
		maxSize = 100
	}
	return &ContentCache{
		entries: make(map[string]*CacheEntry, maxSize),
		maxSize: maxSize,
	}
}

func cacheKey(sessionID, path string) string {
	return sessionID + "\x00" + path
}

// Get retrieves cached content for a file in a session.
// Returns (content, contentHash, true) if found and fresh, or ("", "", false) otherwise.
// A cache hit updates the access time and count.
func (c *ContentCache) Get(sessionID, path string) (string, string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := cacheKey(sessionID, path)
	entry, ok := c.entries[key]
	if !ok {
		return "", "", false
	}

	// Verify file hasn't changed since caching
	currentHash, err := computeFileHash(path)
	if err != nil {
		// File might not exist anymore — invalidate
		delete(c.entries, key)
		return "", "", false
	}

	if currentHash != entry.ContentHash {
		// File changed since caching — invalidate stale entry
		delete(c.entries, key)
		return "", "", false
	}

	entry.LastAccess = time.Now()
	entry.AccessCount++
	return entry.Content, entry.ContentHash, true
}

// Put stores file content in the cache for a given session and path.
func (c *ContentCache) Put(sessionID, path, content string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := cacheKey(sessionID, path)

	// Evict LRU entry if at capacity
	if len(c.entries) >= c.maxSize {
		c.evictLRU()
	}

	hash := sha256.Sum256([]byte(content))
	contentHash := hex.EncodeToString(hash[:])

	c.entries[key] = &CacheEntry{
		Path:        path,
		ContentHash: contentHash,
		Content:     content,
		LastAccess:  time.Now(),
		AccessCount: 1,
	}
}

// Invalidate removes a cached entry, typically after the file has been edited.
func (c *ContentCache) Invalidate(sessionID, path string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := cacheKey(sessionID, path)
	delete(c.entries, key)
}

// InvalidateAll removes all cached entries for a session.
func (c *ContentCache) InvalidateAll(sessionID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	prefix := sessionID + "\x00"
	for key := range c.entries {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(c.entries, key)
		}
	}
}

// IsHot returns true if the file was accessed in the recent N lookups.
// This is used to determine if the model "knows" the file content and
// can skip the read-before-edit safety gate.
func (c *ContentCache) IsHot(sessionID, path string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := cacheKey(sessionID, path)
	entry, ok := c.entries[key]
	if !ok {
		return false
	}

	// Consider hot if accessed in last 10 minutes
	return time.Since(entry.LastAccess) < 10*time.Minute && entry.AccessCount >= 1
}

// ContentHash computes the SHA-256 hash of the file on disk.
// Returns empty string if the file cannot be read.
func (c *ContentCache) ContentHash(path string) string {
	hash, err := computeFileHash(path)
	if err != nil {
		return ""
	}
	return hash
}

// HasHashVersion checks if the cached content matches the given hash version.
// Returns (content, true) if the hash matches, or ("", false) if stale or missing.
func (c *ContentCache) HasHashVersion(sessionID, path, hashVersion string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := cacheKey(sessionID, path)
	entry, ok := c.entries[key]
	if !ok {
		return "", false
	}

	return entry.Content, entry.ContentHash == hashVersion
}

// Size returns the number of entries currently in the cache.
func (c *ContentCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

// GetStaleDiff returns the diff between cached content and current file content
// when the cache is stale. Returns empty string if file is unchanged or missing.
func (c *ContentCache) GetStaleDiff(sessionID, path string) string {
	c.mu.RLock()
	entry, ok := c.entries[cacheKey(sessionID, path)]
	c.mu.RUnlock()

	if !ok {
		return ""
	}

	current, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	currentStr := string(current)
	if currentStr == entry.Content {
		return ""
	}

	return fmt.Sprintf("File has changed since last read.\nCached hash: %s\nCurrent hash: %s\nCache is stale — please re-read the file.",
		entry.ContentHash[:12], computeFileHashOrEmpty(path)[:12])
}

func (c *ContentCache) evictLRU() {
	var oldest *CacheEntry
	var oldestKey string

	for key, entry := range c.entries {
		if oldest == nil || entry.LastAccess.Before(oldest.LastAccess) {
			oldest = entry
			oldestKey = key
		}
	}

	if oldestKey != "" {
		delete(c.entries, oldestKey)
	}
}

func computeFileHash(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}

func computeFileHashOrEmpty(path string) string {
	h, err := computeFileHash(path)
	if err != nil {
		return ""
	}
	return h
}
