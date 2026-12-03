// 文件功能：以兼容的 JSON map 格式持久化 Discovery 服务历史。
package jsonstore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Store 将服务历史保存到指定 JSON 文件。
type Store struct{ Path string }

// Load 读取历史文件；文件不存在或为空时返回空历史。
func (s Store) Load() (map[string]int, error) {
	data, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		return map[string]int{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read history %q: %w", s.Path, err)
	}
	result := map[string]int{}
	if len(data) == 0 {
		return result, nil
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode history %q: %w", s.Path, err)
	}
	return result, nil
}

// Save 使用临时文件和原子替换写入历史。
func (s Store) Save(history map[string]int) error {
	if s.Path == "" {
		return fmt.Errorf("history path is empty")
	}
	data, err := json.MarshalIndent(history, "", " ")
	if err != nil {
		return fmt.Errorf("encode history: %w", err)
	}
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return fmt.Errorf("create history directory %q: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".discovery-history-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary history file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0640); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("set history file permissions: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temporary history file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temporary history file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary history file: %w", err)
	}
	if err := os.Rename(tmpName, s.Path); err != nil {
		return fmt.Errorf("replace history %q: %w", s.Path, err)
	}
	return nil
}

// Clear 持久化空历史。
func (s Store) Clear() error { return s.Save(map[string]int{}) }
