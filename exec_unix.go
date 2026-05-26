//go:build unix

package main

import (
	"os"
	"syscall"
)

// syscallExec 使用 syscall.Exec 替换当前进程为指定命令
// 成功时不会返回（当前进程被替换）
func syscallExec(path string, argv []string) error {
	return syscall.Exec(path, argv, os.Environ())
}
