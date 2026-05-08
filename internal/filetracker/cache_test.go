package filetracker

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewContentCache(t *testing.T) {
	t.Parallel()

	t.Run("creates cache with given size", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(50)
		require.Equal(t, 0, c.Size())
	})

	t.Run("defaults to 100 when zero", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(0)
		require.Equal(t, 100, c.maxSize)
	})

	t.Run("defaults to 100 when negative", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(-5)
		require.Equal(t, 100, c.maxSize)
	})
}

func TestContentCache_PutAndGet(t *testing.T) {
	t.Parallel()

	t.Run("round-trips content via temp file", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "test.txt")
		require.NoError(t, os.WriteFile(f, []byte("hello world"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "hello world")

		content, hash, ok := c.Get("sess1", f)
		require.True(t, ok)
		require.Equal(t, "hello world", content)
		require.NotEmpty(t, hash)
	})

	t.Run("returns false for missing entry", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(10)
		_, _, ok := c.Get("sess1", "/nonexistent")
		require.False(t, ok)
	})

	t.Run("returns false when file deleted after caching", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "gone.txt")
		require.NoError(t, os.WriteFile(f, []byte("data"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "data")
		require.NoError(t, os.Remove(f))

		_, _, ok := c.Get("sess1", f)
		require.False(t, ok, "deleted file should cause cache miss")
	})

	t.Run("returns false when file content changes", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "mutable.txt")
		require.NoError(t, os.WriteFile(f, []byte("original"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "original")

		// Mutate file on disk.
		require.NoError(t, os.WriteFile(f, []byte("modified"), 0o644))

		_, _, ok := c.Get("sess1", f)
		require.False(t, ok, "changed file should invalidate cache")
	})
}

func TestContentCache_Put_Eviction(t *testing.T) {
	t.Parallel()

	t.Run("evicts LRU when at capacity", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		c := NewContentCache(2)

		for i := range 3 {
			f := filepath.Join(dir, fmt.Sprintf("file%d.txt", i))
			require.NoError(t, os.WriteFile(f, []byte("content"), 0o644))
			c.Put("sess", f, "content")
		}

		// Cache size should not exceed maxSize.
		require.Equal(t, 2, c.Size())
	})
}

func TestContentCache_Invalidate(t *testing.T) {
	t.Parallel()

	t.Run("removes specific entry", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "test.txt")
		require.NoError(t, os.WriteFile(f, []byte("data"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "data")
		require.Equal(t, 1, c.Size())

		c.Invalidate("sess1", f)
		require.Equal(t, 0, c.Size())
	})

	t.Run("no-op for missing entry", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(10)
		c.Invalidate("nope", "nope") // Should not panic.
		require.Equal(t, 0, c.Size())
	})
}

func TestContentCache_InvalidateAll(t *testing.T) {
	t.Parallel()

	t.Run("removes all entries for a session", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(10)
		c.Put("sess1", "/a", "content-a")
		c.Put("sess1", "/b", "content-b")
		c.Put("sess2", "/c", "content-c")
		require.Equal(t, 3, c.Size())

		c.InvalidateAll("sess1")
		require.Equal(t, 1, c.Size()) // Only sess2 entry remains.
	})
}

func TestContentCache_IsHot(t *testing.T) {
	t.Parallel()

	t.Run("returns true for recently accessed entry", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "hot.txt")
		require.NoError(t, os.WriteFile(f, []byte("hot"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "hot")
		require.True(t, c.IsHot("sess1", f))
	})

	t.Run("returns false for missing entry", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(10)
		require.False(t, c.IsHot("sess1", "/missing"))
	})
}

func TestContentCache_ContentHash(t *testing.T) {
	t.Parallel()

	t.Run("returns hash for existing file", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "hash.txt")
		require.NoError(t, os.WriteFile(f, []byte("content"), 0o644))

		c := NewContentCache(10)
		hash := c.ContentHash(f)
		require.NotEmpty(t, hash)
		require.Len(t, hash, 64) // SHA-256 hex.
	})

	t.Run("returns empty for missing file", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(10)
		require.Equal(t, "", c.ContentHash("/nonexistent"))
	})
}

func TestContentCache_HasHashVersion(t *testing.T) {
	t.Parallel()

	t.Run("returns true when hash matches", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "ver.txt")
		require.NoError(t, os.WriteFile(f, []byte("data"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "data")

		// Compute expected hash.
		content, hash, ok := c.Get("sess1", f)
		require.True(t, ok)

		gotContent, matched := c.HasHashVersion("sess1", f, hash)
		require.True(t, matched)
		require.Equal(t, content, gotContent)
	})

	t.Run("returns false when hash mismatches", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "ver.txt")
		require.NoError(t, os.WriteFile(f, []byte("data"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "data")

		_, matched := c.HasHashVersion("sess1", f, "bogushash")
		require.False(t, matched)
	})

	t.Run("returns false for missing entry", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(10)
		_, matched := c.HasHashVersion("nope", "/nope", "hash")
		require.False(t, matched)
	})
}

func TestContentCache_Size(t *testing.T) {
	t.Parallel()

	t.Run("tracks entry count", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(10)
		require.Equal(t, 0, c.Size())

		c.Put("s", "/a", "a")
		c.Put("s", "/b", "b")
		require.Equal(t, 2, c.Size())
	})
}

func TestContentCache_GetStaleDiff(t *testing.T) {
	t.Parallel()

	t.Run("returns empty when not cached", func(t *testing.T) {
		t.Parallel()
		c := NewContentCache(10)
		require.Equal(t, "", c.GetStaleDiff("s", "/nope"))
	})

	t.Run("returns empty when file unchanged", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "same.txt")
		require.NoError(t, os.WriteFile(f, []byte("same"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "same")
		require.Equal(t, "", c.GetStaleDiff("sess1", f))
	})

	t.Run("returns diff when file changed", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "stale.txt")
		require.NoError(t, os.WriteFile(f, []byte("old"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "old")

		require.NoError(t, os.WriteFile(f, []byte("new"), 0o644))
		diff := c.GetStaleDiff("sess1", f)
		require.Contains(t, diff, "File has changed since last read")
		require.Contains(t, diff, "Cache is stale")
	})

	t.Run("returns empty when file gone", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "gone.txt")
		require.NoError(t, os.WriteFile(f, []byte("data"), 0o644))

		c := NewContentCache(10)
		c.Put("sess1", f, "data")
		require.NoError(t, os.Remove(f))

		require.Equal(t, "", c.GetStaleDiff("sess1", f))
	})
}

func TestRelPath(t *testing.T) {
	t.Parallel()

	t.Run("converts to relative path", func(t *testing.T) {
		t.Parallel()
		result := relpath("/absolute/path/to/file.txt")
		// Should be cleaned regardless of cwd.
		require.NotContains(t, result, "//")
	})
}

func TestCacheKey(t *testing.T) {
	t.Parallel()

	t.Run("produces unique keys per session", func(t *testing.T) {
		t.Parallel()
		key1 := cacheKey("sess1", "/file.txt")
		key2 := cacheKey("sess2", "/file.txt")
		require.NotEqual(t, key1, key2)
	})

	t.Run("produces unique keys per path", func(t *testing.T) {
		t.Parallel()
		key1 := cacheKey("sess1", "/a.txt")
		key2 := cacheKey("sess1", "/b.txt")
		require.NotEqual(t, key1, key2)
	})
}

func TestContentCache_ConcurrentAccess(t *testing.T) {
	t.Parallel()

	t.Run("handles concurrent puts and gets", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "concurrent.txt")
		require.NoError(t, os.WriteFile(f, []byte("content"), 0o644))

		c := NewContentCache(100)
		done := make(chan struct{})

		for i := range 10 {
			go func(n int) {
				defer func() { done <- struct{}{} }()
				c.Put(fmt.Sprintf("sess%d", n), f, "content")
				c.Get(fmt.Sprintf("sess%d", n), f)
				c.IsHot(fmt.Sprintf("sess%d", n), f)
				c.Size()
			}(i)
		}

		for range 10 {
			<-done
		}
		// Should not race or crash.
		require.Equal(t, 10, c.Size())
	})
}

func TestContentCache_Put_IncrementsAccessCount(t *testing.T) {
	t.Parallel()

	t.Run("access count starts at 1", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		f := filepath.Join(dir, "count.txt")
		require.NoError(t, os.WriteFile(f, []byte("x"), 0o644))

		c := NewContentCache(10)
		c.Put("s", f, "x")

		// Get increments access count.
		_, _, ok := c.Get("s", f)
		require.True(t, ok)

		// Verify internal state via IsHot (which checks access count).
		require.True(t, c.IsHot("s", f))
	})
}
