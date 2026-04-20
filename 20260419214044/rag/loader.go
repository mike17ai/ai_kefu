package rag

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Document 文档结构
type Document struct {
	ID       string            `json:"id"`
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata,omitempty"`
	Source   string            `json:"source"`
}

// DocumentLoader 文档加载器
type DocumentLoader struct {
	dataDir string
}

func NewDocumentLoader(dataDir string) *DocumentLoader {
	return &DocumentLoader{dataDir: dataDir}
}

// LoadAll 加载目录下所有文档
func (dl *DocumentLoader) LoadAll() ([]Document, error) {
	entries, err := os.ReadDir(dl.dataDir)
	if err != nil {
		return nil, err
	}

	var docs []Document
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))
		switch ext {
		case ".txt", ".md":
			doc, err := dl.loadTextFile(filepath.Join(dl.dataDir, entry.Name()))
			if err != nil {
				continue
			}
			docs = append(docs, doc...)
		case ".jsonl":
			doc, err := dl.loadJSONLFile(filepath.Join(dl.dataDir, entry.Name()))
			if err != nil {
				continue
			}
			docs = append(docs, doc...)
		}
	}

	return docs, nil
}

// loadTextFile 加载文本文件
func (dl *DocumentLoader) loadTextFile(path string) ([]Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	filename := filepath.Base(path)
	content := strings.TrimSpace(string(data))
	if content == "" {
		return nil, nil
	}

	return []Document{
		{
			ID:      filename,
			Content: content,
			Source:  path,
			Metadata: map[string]string{
				"filename": filename,
				"type":     "text",
			},
		},
	}, nil
}

// loadJSONLFile 加载 JSONL 文件（每行一个 JSON 对象）
func (dl *DocumentLoader) loadJSONLFile(path string) ([]Document, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	filename := filepath.Base(path)
	var docs []Document
	scanner := bufio.NewScanner(file)
	// 增大缓冲区以支持长行
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// 简单解析：格式为 {"content": "...", "source": "..."} 或纯文本
		content := line
		source := filename

		// 尝试提取 JSON 中的 content 字段
		if strings.HasPrefix(line, "{") {
			content = extractJSONField(line, "content")
			if s := extractJSONField(line, "source"); s != "" {
				source = s
			}
		}

		if content == "" {
			continue
		}

		docs = append(docs, Document{
			ID:      fmt.Sprintf("%s:%d", filename, lineNum),
			Content: content,
			Source:  source,
			Metadata: map[string]string{
				"filename": filename,
				"line":     fmt.Sprintf("%d", lineNum),
				"type":     "jsonl",
			},
		})
	}

	return docs, scanner.Err()
}
