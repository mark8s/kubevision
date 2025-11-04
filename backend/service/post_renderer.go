package service

import (
	"bytes"
	"log"
)

// APIConvertRenderer 实现 Helm PostRenderer 接口，用于 API 版本转换
type APIConvertRenderer struct {
	converter *APIConverter
}

// NewAPIConvertRenderer 创建 API 转换渲染器
func NewAPIConvertRenderer() *APIConvertRenderer {
	return &APIConvertRenderer{
		converter: NewAPIConverter(),
	}
}

// Run 实现 postrender.PostRenderer 接口
// 接收 Helm 渲染的 manifest，转换后返回
func (r *APIConvertRenderer) Run(renderedManifests *bytes.Buffer) (*bytes.Buffer, error) {
	original := renderedManifests.String()

	log.Printf("📝 开始转换 manifest (大小: %d bytes)", len(original))

	// 转换 manifest
	converted, err := r.converter.ConvertManifest(original)
	if err != nil {
		log.Printf("❌ API 转换失败: %v，使用原始 manifest", err)
		return renderedManifests, nil // 转换失败时返回原始内容，不中断安装
	}

	if converted != original {
		log.Printf("✅ API 转换完成，已自动升级过时的 API 版本")
	} else {
		log.Printf("ℹ️  无需转换 API 版本")
	}

	return bytes.NewBufferString(converted), nil
}
