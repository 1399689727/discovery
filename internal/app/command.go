// 文件功能：解析 Discovery 命令名称与调试开关，不执行任何业务副作用。
package app

import "fmt"

// Options 保存命令行解析结果。
type Options struct {
	Command string
	Debug   bool
}

// ParseArgs 解析四种命令和 --debug；未提供命令时默认为 query。
func ParseArgs(args []string) (Options, error) {
	options := Options{Command: "query"}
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
		switch arg {
		case "query", "update", "update_force", "delete":
			options.Command = arg
			commandSeen = true
		default:
			return Options{}, fmt.Errorf("invalid command %q; expected query, update, update_force, or delete", arg)
		}
	}
	return options, nil
}
