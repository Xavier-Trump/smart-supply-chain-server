package captcha

import (
	"sync"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/mojocn/base64Captcha"
)

// mockStore is a simple map-based implementation of base64Captcha.Store,
// used in tests to avoid a real Redis dependency. Its Set/Get/Verify logic
// mirrors RedisStore exactly.
type mockStore struct {
	mu   sync.Mutex
	data map[string]string
}

func newMockStore() *mockStore {
	return &mockStore{data: make(map[string]string)}
}

func (m *mockStore) Set(id string, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data["captcha_codes:"+id] = value
}

func (m *mockStore) Get(id string, clear bool) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := "captcha_codes:" + id
	val, ok := m.data[key]
	if !ok {
		return ""
	}
	if clear {
		delete(m.data, key)
	}
	return val
}

func (m *mockStore) Verify(id string, answer string, clear bool) bool {
	val := m.Get(id, clear)
	return val != "" && val == answer
}

// stubRedisStore returns a *RedisStore with a nil client. It is only used to
// construct a *Service so we can test NewService's driver selection. Do NOT
// call Set/Get/Verify on it — the nil client will panic.
func stubRedisStore() *RedisStore {
	return &RedisStore{client: nil, ttl: 0}
}

func TestNewService_DriverSelection(t *testing.T) {
	tests := []struct {
		name       string
		captchaCfg config.CaptchaConfig
		wantMath   bool // true = math driver, false = string driver
	}{
		{
			name:       "math",
			captchaCfg: config.CaptchaConfig{Type: "math", Enabled: true},
			wantMath:   true,
		},
		{
			name:       "char_default",
			captchaCfg: config.CaptchaConfig{Type: "char", Enabled: true},
			wantMath:   false,
		},
		{
			name:       "unknown_falls_back_to_string",
			captchaCfg: config.CaptchaConfig{Type: "bogus", Enabled: true},
			wantMath:   false,
		},
		{
			name:       "empty_type_falls_back_to_string",
			captchaCfg: config.CaptchaConfig{Type: "", Enabled: true},
			wantMath:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set global config — the real code reads config.Cfg.Captcha.Type
			config.Cfg = &config.Config{Captcha: tt.captchaCfg}
			svc := NewService(stubRedisStore())

			if svc == nil {
				t.Fatal("NewService returned nil")
			}
			if svc.store == nil {
				t.Fatal("service.store is nil")
			}
			if svc.driver == nil {
				t.Fatal("service.driver is nil")
			}

			// Quick smoke: the driver should produce a non-empty DrawCaptcha result.
			id, img, err := base64Captcha.NewCaptcha(svc.driver, newMockStore()).Generate()
			if err != nil {
				t.Fatalf("Generate() returned error: %v", err)
			}
			if id == "" {
				t.Error("Generate() returned empty id")
			}
			if img == "" {
				t.Error("Generate() returned empty image")
			}
			t.Logf("driver=%s  id=%s  img_len=%d", tt.captchaCfg.Type, id, len(img))
		})
	}
}

func TestGenerate_StoresAnswer(t *testing.T) {
	config.Cfg = &config.Config{Captcha: config.CaptchaConfig{Type: "math", Enabled: true}}
	store := newMockStore()
	svc := NewService(stubRedisStore())

	// Generate via the real Service.Generate (which wraps base64Captcha.NewCaptcha).
	// We can't call svc.Generate() directly because svc.store is the stub (nil client).
	// Instead, exercise the same code path with the mock store.
	c := base64Captcha.NewCaptcha(svc.driver, store)
	id, img, err := c.Generate()
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if id == "" || img == "" {
		t.Fatal("Generate() returned empty result")
	}

	// Verify the answer was stored under the expected key.
	// Since we don't know the answer a priori, just check the key exists.
	stored := store.Get(id, false)
	if stored == "" {
		t.Error("captcha answer was not stored after Generate()")
	}
	t.Logf("id=%s  stored_answer=%s", id, stored)
}

func TestMockStore_SetAndGet(t *testing.T) {
	store := newMockStore()

	// Set a value
	store.Set("abc-123", "42")

	// Get without clear — should return the value
	got := store.Get("abc-123", false)
	if got != "42" {
		t.Errorf("Get(false) = %q, want %q", got, "42")
	}

	// Value should still be present after non-clearing Get
	got2 := store.Get("abc-123", false)
	if got2 != "42" {
		t.Errorf("second Get(false) = %q, want %q after non-clearing read", got2, "42")
	}

	// Get with clear=true — should return the value and delete it
	got3 := store.Get("abc-123", true)
	if got3 != "42" {
		t.Errorf("Get(true) = %q, want %q", got3, "42")
	}

	// After clear, value should be gone
	got4 := store.Get("abc-123", false)
	if got4 != "" {
		t.Errorf("Get after clear = %q, want empty string", got4)
	}
}

func TestMockStore_Get_MissingKey(t *testing.T) {
	store := newMockStore()

	got := store.Get("nonexistent", false)
	if got != "" {
		t.Errorf("Get on missing key = %q, want empty string", got)
	}

	// clear=true on a missing key should not panic
	got2 := store.Get("nonexistent", true)
	if got2 != "" {
		t.Errorf("Get(true) on missing key = %q, want empty string", got2)
	}
}

func TestMockStore_Verify(t *testing.T) {
	store := newMockStore()

	store.Set("key-1", "hello")

	t.Run("correct_answer_no_clear", func(t *testing.T) {
		if !store.Verify("key-1", "hello", false) {
			t.Error("Verify returned false for correct answer")
		}
		// Key should still exist
		if store.Get("key-1", false) != "hello" {
			t.Error("key was deleted even though clear=false")
		}
	})

	t.Run("wrong_answer", func(t *testing.T) {
		if store.Verify("key-1", "wrong", false) {
			t.Error("Verify returned true for wrong answer")
		}
	})

	t.Run("correct_answer_with_clear", func(t *testing.T) {
		store.Set("key-2", "world")
		if !store.Verify("key-2", "world", true) {
			t.Error("Verify returned false for correct answer")
		}
		// Key should be deleted
		if store.Get("key-2", false) != "" {
			t.Error("key was not deleted after Verify with clear=true")
		}
	})

	t.Run("missing_key", func(t *testing.T) {
		if store.Verify("key-3", "anything", false) {
			t.Error("Verify returned true for missing key")
		}
	})

	t.Run("case_sensitive", func(t *testing.T) {
		store.Set("key-cs", "AbCd")
		if store.Verify("key-cs", "abcd", false) {
			t.Error("Verify should be case-sensitive, but returned true for wrong case")
		}
		if !store.Verify("key-cs", "AbCd", false) {
			t.Error("Verify returned false for exact-case match")
		}
	})
}

func TestMockStore_Verify_EmptyAnswer(t *testing.T) {
	store := newMockStore()
	store.Set("k", "")

	// Verify rejects empty stored values (val != "" guard in RedisStore.Verify).
	// This is correct for captchas — a captcha answer is never the empty string.
	if store.Verify("k", "", false) {
		t.Error("Verify returned true when stored value is empty — should refuse empty answers")
	}
	if store.Verify("k", "something", false) {
		t.Error("Verify returned true for non-empty answer when stored value is empty")
	}
}

func TestMockStore_Concurrency(t *testing.T) {
	store := newMockStore()
	var wg sync.WaitGroup

	// Concurrent writes
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			store.Set("concurrent", "val")
		}(i)
	}
	wg.Wait()

	// Value should be present (not corrupted)
	got := store.Get("concurrent", false)
	if got != "val" {
		t.Errorf("concurrent Set resulted in %q, want %q", got, "val")
	}

	// Concurrent reads
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v := store.Get("concurrent", false)
			if v != "" && v != "val" {
				t.Errorf("concurrent Get got unexpected value %q", v)
			}
		}()
	}
	wg.Wait()
}

func TestNewRedisStore(t *testing.T) {
	// Only test that NewRedisStore returns a non-nil store with the correct TTL.
	// We pass nil for the client because the constructor does not call it.
	rs := NewRedisStore(nil)
	if rs == nil {
		t.Fatal("NewRedisStore returned nil")
	}
	if rs.ttl != 2*60*1_000_000_000 { // 2 minutes in nanoseconds
		t.Errorf("expected ttl = 2m, got %v", rs.ttl)
	}
}
