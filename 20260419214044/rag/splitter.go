package rag

import (
	"strings"
	"unicode/utf8"
)

// TextSplitter 文本分块器
type TextSplitter struct {
	chunkSize    int // 每块最大字符数
	chunkOverlap int // 重叠字符数
	separator    string
}

func NewTextSplitter(chunkSize, chunkOverlap int) *TextSplitter {
	if chunkSize <= 0 {
		chunkSize = 500
	}
	if chunkOverlap < 0 {
		chunkOverlap = 50
	}
	if chunkOverlap >= chunkSize {
		chunkOverlap = chunkSize / 4
	}
	return &TextSplitter{
		chunkSize:    chunkSize,
		chunkOverlap: chunkOverlap,
		separator:    "\n\n",
	}
}

// Chunk 将文档分割成小块
func (ts *TextSplitter) Chunk(doc Document) []Chunk {
	var chunks []Chunk

	// 先按分隔符分段
	segments := ts.splitSegments(doc.Content)

	currentText := ""
	chunkIndex := 0

	for _, seg := range segments {
		// 如果单段超长，需要进一步分割
		if utf8.RuneCountInString(seg) > ts.chunkSize {
			// 先把当前积累的文本输出
			if currentText != "" {
				chunks = append(chunks, Chunk{
					DocumentID: doc.ID,
					Index:      chunkIndex,
					Content:    strings.TrimSpace(currentText),
					Source:     doc.Source,
					Metadata:   doc.Metadata,
				})
				chunkIndex++
				// 保留重叠
				currentText = ts.getOverlap(currentText)
			}
			// 按句子分割长段
			subChunks := ts.splitLongSegment(seg, doc, chunkIndex)
			chunks = append(chunks, subChunks...)
			chunkIndex += len(subChunks)
			if len(subChunks) > 0 {
				currentText = ts.getOverlap(subChunks[len(subChunks)-1].Content)
			}
			continue
		}

		testText := currentText
		if testText != "" {
			testText += "\n\n"
		}
		testText += seg

		if utf8.RuneCountInString(testText) > ts.chunkSize {
			if currentText != "" {
				chunks = append(chunks, Chunk{
					DocumentID: doc.ID,
					Index:      chunkIndex,
					Content:    strings.TrimSpace(currentText),
					Source:     doc.Source,
					Metadata:   doc.Metadata,
				})
				chunkIndex++
			}
			currentText = ts.getOverlap(currentText)
			if currentText != "" {
				currentText += "\n\n"
			}
			currentText += seg
		} else {
			currentText = testText
		}
	}

	// 处理最后一块
	if strings.TrimSpace(currentText) != "" {
		chunks = append(chunks, Chunk{
			DocumentID: doc.ID,
			Index:      chunkIndex,
			Content:    strings.TrimSpace(currentText),
			Source:     doc.Source,
			Metadata:   doc.Metadata,
		})
	}

	return chunks
}

// ChunkAll 对多个文档分块
func (ts *TextSplitter) ChunkAll(docs []Document) []Chunk {
	var allChunks []Chunk
	for _, doc := range docs {
		allChunks = append(allChunks, ts.Chunk(doc)...)
	}
	return allChunks
}

func (ts *TextSplitter) splitSegments(text string) []string {
	parts := strings.Split(text, ts.separator)
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func (ts *TextSplitter) splitLongSegment(seg string, doc Document, startIdx int) []Chunk {
	// 按句子分割
	sentences := ts.splitSentences(seg)
	var chunks []Chunk
	current := ""
	idx := startIdx

	for _, s := range sentences {
		test := current
		if test != "" {
			test += " "
		}
		test += s

		if utf8.RuneCountInString(test) > ts.chunkSize && current != "" {
			chunks = append(chunks, Chunk{
				DocumentID: doc.ID,
				Index:      idx,
				Content:    strings.TrimSpace(current),
				Source:     doc.Source,
				Metadata:   doc.Metadata,
			})
			idx++
			current = ts.getOverlap(current)
		} else {
			current = test
		}
	}

	if strings.TrimSpace(current) != "" {
		chunks = append(chunks, Chunk{
			DocumentID: doc.ID,
			Index:      idx,
			Content:    strings.TrimSpace(current),
			Source:     doc.Source,
			Metadata:   doc.Metadata,
		})
	}

	return chunks
}

func (ts *TextSplitter) splitSentences(text string) []string {
	// 简单的中文/英文句子分割
	separators := []string{"。", "！", "？", ".", "!", "?", "\n"}
	sentences := []string{text}

	for _, sep := range separators {
		var newSentences []string
		for _, s := range sentences {
			parts := strings.Split(s, sep)
			for i, p := range parts {
				p = strings.TrimSpace(p)
				if p == "" {
					continue
				}
				// 保留分隔符（除了最后一部分）
				if i < len(parts)-1 {
					p += sep
				}
				newSentences = append(newSentences, p)
			}
		}
		sentences = newSentences
	}

	return sentences
}

func (ts *TextSplitter) getOverlap(text string) string {
	runes := []rune(text)
	if len(runes) <= ts.chunkOverlap {
		return text
	}
	return string(runes[len(runes)-ts.chunkOverlap:])
}
