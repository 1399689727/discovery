// 文件功能：解析 N9E 服务分支和人工维护分支配置。
package config

import (
	"fmt"
	"strconv"
	"strings"
)

// N9EServiceBranches 将 service:branchID 配置解析为服务到分支 ID 的映射。
func (c Config) N9EServiceBranches() (map[string]int, error) {
	branches := make(map[string]int)
	for _, item := range strings.Split(c.N9E.N9eBranches, "|") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		parts := strings.SplitN(item, ":", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
			return nil, fmt.Errorf("configuration key n9e.N9eBranches must use service:branchID entries")
		}
		branchID, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || branchID <= 0 {
			return nil, fmt.Errorf("configuration key n9e.N9eBranches contains an invalid branch ID")
		}
		branches[strings.TrimSpace(parts[0])] = branchID
	}
	return branches, nil
}

// N9EManualBranches 返回禁止自动删除的人工维护分支名集合。
func (c Config) N9EManualBranches() map[string]struct{} {
	branches := make(map[string]struct{})
	for _, branch := range strings.Split(c.N9E.N9eManualBranches, "|") {
		branch = strings.TrimSpace(branch)
		if branch != "" {
			branches[branch] = struct{}{}
		}
	}
	return branches
}
