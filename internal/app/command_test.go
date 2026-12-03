// 文件功能：验证命令行默认值、命令有效性及 --debug 位置。
package app

import "testing"

// TestParseArgsDefaultsToQuery 验证未提供命令时默认执行 query。
func TestParseArgsDefaultsToQuery(t *testing.T) {
	options, err := ParseArgs(nil)
	if err != nil {
		t.Fatalf("ParseArgs(): %v", err)
	}
	if options.Command != "query" || options.Debug {
		t.Fatalf("ParseArgs() = %+v, want query with debug disabled", options)
	}
}

// TestParseArgsAcceptsCommandsAndDebug 验证四个命令及前后位置的调试开关。
func TestParseArgsAcceptsCommandsAndDebug(t *testing.T) {
	tests := [][]string{{"query"}, {"--debug", "update"}, {"update_force", "--debug"}, {"delete"}}
	for _, args := range tests {
		if _, err := ParseArgs(args); err != nil {
			t.Errorf("ParseArgs(%v): %v", args, err)
		}
	}
	options, err := ParseArgs([]string{"delete", "--debug"})
	if err != nil || !options.Debug || options.Command != "delete" {
		t.Fatalf("ParseArgs(delete --debug) = %+v, %v", options, err)
	}
}

// TestParseArgsRejectsInvalidInput 验证未知命令、未知选项和多个命令都会失败。
func TestParseArgsRejectsInvalidInput(t *testing.T) {
	for _, args := range [][]string{{"invalid"}, {"--other"}, {"query", "delete"}} {
		if _, err := ParseArgs(args); err == nil {
			t.Errorf("ParseArgs(%v) unexpectedly succeeded", args)
		}
	}
}
