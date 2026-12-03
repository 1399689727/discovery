// 文件功能：验证历史 JSON 存储兼容读取、写入和清空行为。
package jsonstore

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestStoreRoundTrip 验证 JSON 历史读写和空历史清理。
func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	store := Store{Path: path}
	if got, err := store.Load(); err != nil || len(got) != 0 {
		t.Fatalf("Load() = %v, %v; want empty history", got, err)
	}
	want := map[string]int{"123:::mysqld": 3306}
	if err := store.Save(want); err != nil {
		t.Fatalf("Save(): %v", err)
	}
	got, err := store.Load()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Load() = %v, %v; want %v", got, err, want)
	}
	if err := store.Clear(); err != nil {
		t.Fatalf("Clear(): %v", err)
	}
	got, err = store.Load()
	if err != nil || len(got) != 0 {
		t.Fatalf("Load() after Clear = %v, %v; want empty", got, err)
	}
}

// TestStorePreservesExistingFormat 验证当前历史文件 map JSON 可直接读取。
func TestStorePreservesExistingFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	data := []byte(`{"456:::redis-server":6379}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := (Store{Path: path}).Load()
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	if got["456:::redis-server"] != 6379 {
		t.Fatalf("unexpected history: %v", got)
	}
}
