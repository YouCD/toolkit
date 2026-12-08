package file

import (
	"fmt"
	"io/fs"
	"os"
)

// ChmodRecursive 递归修改文件权限
func ChmodRecursive(path string, mode os.FileMode) error {
	// 用 os.Root + fs.WalkDir 避免 Walk 回调中拼接路径的符号链接 TOCTOU 竞态
	root, err := os.OpenRoot(path)
	if err != nil {
		return fmt.Errorf("打开目录失败: %w", err)
	}
	defer func() { _ = root.Close() }()
	//nolint:wrapcheck // 直接透传 fs.WalkDir 的遍历错误, 回调内部已逐处处理
	return fs.WalkDir(root.FS(), ".", func(name string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return root.Chmod(name, mode)
	})
}
