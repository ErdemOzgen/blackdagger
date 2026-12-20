package filecache

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// These regression checks run against the production package.
func TestCacheUniqueKeys(t *testing.T) {
	f := filepath.Join(t.TempDir(), "demo")
	if err := os.WriteFile(f, []byte("A"), 0600); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(f)
	if err != nil {
		t.Fatal(err)
	}
	c := New[string](0, time.Hour)
	c.Store(f, "A", fi)
	c.Store(f, "A", fi)
	if c.items.Load() != 1 {
		t.Errorf("items = %d, want 1", c.items.Load())
	}
}

func TestCacheInvalidateMissing(t *testing.T) {
	c := New[string](0, time.Hour)
	c.Invalidate("missing")
	if c.items.Load() != 0 {
		t.Errorf("items = %d, want 0", c.items.Load())
	}
}

func TestCacheSameSecond(t *testing.T) {
	f := filepath.Join(t.TempDir(), "demo")
	c := New[string](0, time.Hour)
	var last time.Time
	for i, v := range []string{"A", "B"} {
		if e := os.WriteFile(f, []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
		stamp := time.Unix(1700000000, int64((i+1)*200000000))
		if e := os.Chtimes(f, stamp, stamp); e != nil {
			t.Fatal(e)
		}
		fi, e := os.Stat(f)
		if e != nil {
			t.Fatal(e)
		}
		if i > 0 && (!fi.ModTime().After(last) || fi.ModTime().Unix() != last.Unix()) {
			t.Skip("filesystem must support sub-second file timestamps")
		}
		last = fi.ModTime()
		got, e := c.LoadLatest(f, func() (string, error) { b, e := os.ReadFile(f); return string(b), e })
		if e != nil {
			t.Fatal(e)
		}
		if got != v {
			t.Errorf("got %s, want %s", got, v)
		}
	}
}

func TestG12ConcurrentAccounting(t *testing.T) {
	c := New[string](2, time.Hour)
	dir := t.TempDir()
	files := []string{"a", "b", "c", "d"}
	for i, key := range files {
		files[i] = filepath.Join(dir, key)
		if err := os.WriteFile(files[i], []byte("value"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			for j := range 100 {
				f := files[(j+i)%len(files)]
				switch (j + 2*i) % 5 {
				case 0:
					c.Invalidate(f)
				case 1:
					c.evict()
				default:
					v, err := c.LoadLatest(f, func() (string, error) { return "value", nil })
					if err != nil || v != "value" {
						t.Error("unexpected read")
					}
				}
			}
		})
	}
	wg.Wait()
	var count int32
	c.entries.Range(func(_, _ any) bool { count++; return true })
	if c.items.Load() != count {
		t.Fatalf("items %d unique %d", c.items.Load(), count)
	}
}
