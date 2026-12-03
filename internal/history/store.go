// 文件功能：定义服务历史存储边界，供命令用例使用。
package history

// Store 负责读取、替换和清空本地发现历史。
type Store interface {
	Load() (map[string]int, error)
	Save(map[string]int) error
	Clear() error
}
