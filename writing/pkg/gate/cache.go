package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
)

// Cache manages thread-safe caching of audit reports across runs and memory.
type Cache struct {
	mu       sync.RWMutex
	dir      string
	enabled  bool
	memCache map[string]*AuditReport
}

// NewCache creates a new Cache instance. If dir is non-empty and enabled is true,
// it uses the directory for persistent storage.
func NewCache(dir string, enabled bool) *Cache {
	return &Cache{
		dir:      dir,
		enabled:  enabled,
		memCache: make(map[string]*AuditReport),
	}
}

// DefaultCacheDir resolves the user-scoped cache directory, falling back to a
// per-UID temporary directory when XDG_CACHE_HOME / HOME are unavailable.
func DefaultCacheDir() string {
	if uCache, err := os.UserCacheDir(); err == nil && uCache != "" {
		return filepath.Join(uCache, "quality_gate")
	}
	return filepath.Join(os.TempDir(), fmt.Sprintf("quality_gate_cache_%d", os.Getuid()))
}

// RulesVersion provides an explicit semantic epoch alongside the automatic
// binary/VCS build fingerprint.
const RulesVersion = "2026-11-21.1"

var (
	binaryFingerprintOnce sync.Once
	binaryFingerprintVal  string
)

func binaryFingerprint() string {
	binaryFingerprintOnce.Do(func() {
		h := sha256.New()
		h.Write([]byte(RulesVersion))
		if exePath, err := os.Executable(); err == nil && exePath != "" {
			if f, err := os.Open(exePath); err == nil {
				_, _ = io.Copy(h, f)
				_ = f.Close()
			}
		}
		if bi, ok := debug.ReadBuildInfo(); ok && bi != nil {
			h.Write([]byte(bi.GoVersion))
			for _, s := range bi.Settings {
				if s.Key == "vcs.revision" || s.Key == "vcs.modified" || s.Key == "vcs.time" {
					h.Write([]byte(s.Key))
					h.Write([]byte("="))
					h.Write([]byte(s.Value))
					h.Write([]byte{0})
				}
			}
		}
		binaryFingerprintVal = hex.EncodeToString(h.Sum(nil))
	})
	return binaryFingerprintVal
}

func cloneReport(rep *AuditReport) *AuditReport {
	if rep == nil {
		return nil
	}
	cp := *rep
	if rep.Metrics.ConcreteAnchorLagWords != nil {
		v := *rep.Metrics.ConcreteAnchorLagWords
		cp.Metrics.ConcreteAnchorLagWords = &v
	}
	if rep.Violations != nil {
		cp.Violations = make([]Violation, len(rep.Violations))
		for i, viol := range rep.Violations {
			if viol.Line != nil {
				lineCopy := *viol.Line
				viol.Line = &lineCopy
			}
			cp.Violations[i] = viol
		}
	}
	return &cp
}

func (c *Cache) key(content []byte, profile string, level Level) string {
	if level == "" {
		level = LevelStandard
	}
	h := sha256.New()
	h.Write([]byte(RulesVersion))
	h.Write([]byte{0})
	h.Write([]byte(binaryFingerprint()))
	h.Write([]byte{0})
	h.Write(content)
	h.Write([]byte{0})
	h.Write([]byte(profile))
	h.Write([]byte{0})
	h.Write([]byte(level))
	return hex.EncodeToString(h.Sum(nil))
}

// Get retrieves a cached audit report using LevelStandard.
func (c *Cache) Get(content []byte, profile string) (*AuditReport, bool) {
	return c.GetWithLevel(content, profile, LevelStandard)
}

// GetWithLevel retrieves a cached audit report for a given level.
func (c *Cache) GetWithLevel(content []byte, profile string, level Level) (*AuditReport, bool) {
	if !c.enabled {
		return nil, false
	}
	k := c.key(content, profile, level)

	c.mu.RLock()
	rep, ok := c.memCache[k]
	c.mu.RUnlock()
	if ok {
		return cloneReport(rep), true
	}

	if c.dir == "" {
		return nil, false
	}

	cacheFile := filepath.Join(c.dir, k+".json")
	data, err := os.ReadFile(cacheFile)
	if err != nil {
		return nil, false
	}

	var report AuditReport
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, false
	}

	c.mu.Lock()
	c.memCache[k] = cloneReport(&report)
	c.mu.Unlock()

	return cloneReport(&report), true
}

// Put stores an audit report in the cache using report's level.
func (c *Cache) Put(content []byte, profile string, report *AuditReport) {
	if report == nil {
		return
	}
	c.PutWithLevel(content, profile, report.Level, report)
}

// PutWithLevel stores an audit report in the cache for a specific level using atomic rename.
func (c *Cache) PutWithLevel(content []byte, profile string, level Level, report *AuditReport) {
	if !c.enabled || report == nil {
		return
	}
	k := c.key(content, profile, level)
	cloned := cloneReport(report)

	c.mu.Lock()
	c.memCache[k] = cloned
	c.mu.Unlock()

	if c.dir == "" {
		return
	}

	if err := os.MkdirAll(c.dir, 0700); err != nil {
		return
	}
	data, err := json.Marshal(cloned)
	if err != nil {
		return
	}

	tmpFile, err := os.CreateTemp(c.dir, k+".tmp.*")
	if err != nil {
		return
	}
	tmpName := tmpFile.Name()
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
		return
	}
	if err := tmpFile.Chmod(0600); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
		return
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return
	}

	cacheFile := filepath.Join(c.dir, k+".json")
	if err := os.Rename(tmpName, cacheFile); err != nil {
		_ = os.Remove(tmpName)
	}
}
