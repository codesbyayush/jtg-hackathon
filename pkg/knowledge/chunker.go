package knowledge

import "strings"

type Chunker struct {
	MaxChars int
	Overlap  int
}

func NewChunker(maxChars, overlap int) Chunker {
	if maxChars <= 0 {
		maxChars = 1200
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap >= maxChars {
		overlap = maxChars / 4
	}
	return Chunker{MaxChars: maxChars, Overlap: overlap}
}

func (c Chunker) Chunk(doc Document) []Chunk {
	text := cleanContent(doc.Content)
	if text == "" {
		return nil
	}

	var chunks []Chunk
	for start := 0; start < len(text); {
		end := start + c.MaxChars
		if end > len(text) {
			end = len(text)
		} else if boundary := strings.LastIndexAny(text[start:end], "\n. "); boundary > c.MaxChars/2 {
			end = start + boundary + 1
		}
		content := strings.TrimSpace(text[start:end])
		if content != "" {
			chunks = append(chunks, Chunk{
				DocumentID:   doc.ID,
				Ordinal:      len(chunks),
				Service:      doc.Service,
				System:       doc.System,
				DocumentType: doc.Type,
				Title:        doc.Title,
				Content:      content,
				Metadata:     doc.Metadata,
			})
		}
		if end == len(text) {
			break
		}
		start = end - c.Overlap
		if start < 0 {
			start = 0
		}
	}
	return chunks
}

func cleanContent(content string) string {
	lines := strings.Split(content, "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.Join(strings.Fields(line), " ")
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}
	return strings.Join(cleaned, "\n")
}
