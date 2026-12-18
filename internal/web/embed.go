// Package web 嵌入前端构建产物，使后端可执行文件自带静态资源。
package web

import (
	"embed"
	"io/fs"
)

// dist 前端构建产物目录，由 Vite 输出到此位置。
//
//go:embed all:dist
var dist embed.FS

// Dist 返回前端静态资源文件系统。
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic("读取前端构建产物失败: " + err.Error())
	}
	return sub
}
