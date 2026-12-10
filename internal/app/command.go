// 文件功能：解析 Discovery 命令名称与调试开关，不执行任何业务副作用。
package app

import "fmt"

// Command 表示 Discovery 支持的单个操作。
type Command string

const (
	// CommandQuery 只查询当前状态。
	CommandQuery Command = "query"
	// CommandUpdate 执行增量更新。
	CommandUpdate Command = "update"
	// CommandUpdateForce 重建受管监控状态。
	CommandUpdateForce Command = "update_force"
	// CommandDelete 清理受管监控资源。
	CommandDelete Command = "delete"
)

// Options 保存命令行解析结果。
type Options struct {
	Command Command
	Debug   bool
}

// ParseArgs 解析四种命令和 --debug；未提供命令时默认为 query。
func ParseArgs(args []string) (Options, error) {
	options := Options{Command: CommandQuery}
	commandSeen := false
	for _, arg := range args {
		if arg == "--debug" {
			options.Debug = true
			continue
		}
		if len(arg) > 0 && arg[0] == '-' {
			return Options{}, fmt.Errorf("unknown flag %q", arg)
		}
		if commandSeen {
			return Options{}, fmt.Errorf("only one command may be provided")
		}
		command := Command(arg)
		switch command {
		case CommandQuery, CommandUpdate, CommandUpdateForce, CommandDelete:
			options.Command = command
			commandSeen = true
		default:
			return Options{}, fmt.Errorf("invalid command %q; expected query, update, update_force, or delete", arg)
		}
	}
	return options, nil
}
