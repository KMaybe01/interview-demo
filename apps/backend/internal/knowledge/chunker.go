package knowledge

import (
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"
)

type ChunkingStrategy string

const (
	ChunkingRecursive ChunkingStrategy = "recursive"
	ChunkingToken     ChunkingStrategy = "token"
	ChunkingMarkdown  ChunkingStrategy = "markdown"
	ChunkingFixed     ChunkingStrategy = "fixed"
)

// 预编译正则：避免在 Clean / SplitSentences 的每次调用中重复 MustCompile
var (
	whitespaceRegex  = regexp.MustCompile(`\s+`)
	removeCharsRegex = regexp.MustCompile(`[^\w\s\x{4e00}-\x{9fa5}\x{3000}-\x{303f}\x{ff00}-\x{ffef}.,!?;:'"()\[\]{}\-+]`)
	sentenceRegex    = regexp.MustCompile(`[。！？.!?]+`)
)

type TextChunker struct {
	Strategy     ChunkingStrategy
	ChunkSize    int
	ChunkOverlap int
	Separators   []string
}

func NewTextChunker(strategy ChunkingStrategy) *TextChunker {
	switch strategy {
	case ChunkingToken:
		return &TextChunker{
			Strategy:     strategy,
			ChunkSize:    512,
			ChunkOverlap: 50,
			Separators:   []string{"\n\n", "\n", "。", "！", "？", "；", "，", " ", ""},
		}
	case ChunkingMarkdown:
		return &TextChunker{
			Strategy:     strategy,
			ChunkSize:    1000,
			ChunkOverlap: 100,
			Separators:   []string{"\n##", "\n###", "\n####", "\n\n", "\n", "。", " "},
		}
	case ChunkingFixed:
		return &TextChunker{
			Strategy:     strategy,
			ChunkSize:    500,
			ChunkOverlap: 0,
			Separators:   []string{},
		}
	default:
		return &TextChunker{
			Strategy:     ChunkingRecursive,
			ChunkSize:    512,
			ChunkOverlap: 50,
			Separators:   []string{"\n\n", "\n", "。", "！", "？", "；", "，", " ", ""},
		}
	}
}

type Chunk struct {
	Content  string
	Index    int
	Length   int
	Metadata map[string]interface{}
}

func (c *TextChunker) ChunkText(text string) []Chunk {
	switch c.Strategy {
	case ChunkingRecursive:
		return c.recursiveChunk(text, c.Separators, 0)
	case ChunkingToken:
		return c.tokenChunk(text)
	case ChunkingMarkdown:
		return c.markdownChunk(text)
	case ChunkingFixed:
		return c.fixedChunk(text)
	default:
		return c.recursiveChunk(text, c.Separators, 0)
	}
}

func (c *TextChunker) recursiveChunk(text string, separators []string, depth int) []Chunk {
	if len(text) == 0 {
		return nil
	}

	if depth >= len(separators) {
		return c.fixedChunk(text)
	}

	separator := separators[depth]
	remaining := text
	// 缓存剩余文本的 rune 数并随循环递减，避免每轮对整个 remaining 全量计数导致近 O(n²)
	remainingRunes := utf8.RuneCountInString(remaining)
	var chunks []Chunk
	index := 0

	for remainingRunes > 0 {
		if remainingRunes <= c.ChunkSize {
			chunks = append(chunks, Chunk{
				Content: strings.TrimSpace(remaining),
				Index:   index,
				Length:  remainingRunes,
				Metadata: map[string]interface{}{
					"strategy": string(c.Strategy),
					"depth":    depth,
				},
			})
			break
		}

		pos := c.findSplitPoint(remaining, separator)
		if pos == -1 {
			subChunks := c.recursiveChunk(remaining, separators, depth+1)
			for _, sc := range subChunks {
				sc.Index = index
				chunks = append(chunks, sc)
				index++
			}
			break
		}

		prefix := remaining[:pos]
		chunkRunes := utf8.RuneCountInString(prefix)
		chunkText := strings.TrimSpace(prefix)
		if len(chunkText) > 0 {
			chunks = append(chunks, Chunk{
				Content: chunkText,
				Index:   index,
				Length:  chunkRunes,
				Metadata: map[string]interface{}{
					"strategy": string(c.Strategy),
					"depth":    depth,
				},
			})
			index++
		}

		// 保留尾部 ChunkOverlap 个 rune 作为重叠，前面部分本轮消费掉
		overlapRunes := chunkRunes - c.ChunkOverlap
		if overlapRunes < 0 {
			overlapRunes = 0
		}
		if overlapRunes == 0 {
			// 重叠不小于切出的 rune 数时必须至少前进一步，否则原地打转
			overlapRunes = chunkRunes
		}
		if overlapRunes == 0 {
			break
		}
		advanceBytes := c.runeIndexToByte(remaining, overlapRunes)
		remaining = remaining[advanceBytes:]
		remainingRunes -= overlapRunes
	}

	return chunks
}

func (c *TextChunker) tokenChunk(text string) []Chunk {
	words := strings.Fields(text)
	var chunks []Chunk
	index := 0

	for i := 0; i < len(words); i += c.ChunkSize - c.ChunkOverlap {
		end := i + c.ChunkSize
		if end > len(words) {
			end = len(words)
		}

		chunkWords := words[i:end]
		chunkText := strings.Join(chunkWords, " ")

		chunks = append(chunks, Chunk{
			Content: chunkText,
			Index:   index,
			Length:  len(chunkWords),
			Metadata: map[string]interface{}{
				"strategy":   "token",
				"tokenCount": len(chunkWords),
			},
		})
		index++

		if end == len(words) {
			break
		}
	}

	return chunks
}

func (c *TextChunker) markdownChunk(text string) []Chunk {
	lines := strings.Split(text, "\n")
	var chunks []Chunk
	index := 0
	// 用 Builder 累积当前块，替代当前块字符串反复 += 拼接
	var current strings.Builder

	for _, line := range lines {
		if strings.HasPrefix(line, "#") && current.Len() > 0 {
			content := current.String()
			chunks = append(chunks, Chunk{
				Content: strings.TrimSpace(content),
				Index:   index,
				Length:  utf8.RuneCountInString(content),
				Metadata: map[string]interface{}{
					"strategy": "markdown",
					"type":     "section",
				},
			})
			index++
			current.Reset()
			current.WriteString(line)
			current.WriteString("\n")
		} else {
			current.WriteString(line)
			current.WriteString("\n")
		}

		if utf8.RuneCountInString(current.String()) >= c.ChunkSize {
			content := current.String()
			chunks = append(chunks, Chunk{
				Content: strings.TrimSpace(content),
				Index:   index,
				Length:  utf8.RuneCountInString(content),
				Metadata: map[string]interface{}{
					"strategy": "markdown",
					"type":     "overflow",
				},
			})
			index++
			current.Reset()
		}
	}

	if current.Len() > 0 {
		content := current.String()
		chunks = append(chunks, Chunk{
			Content: strings.TrimSpace(content),
			Index:   index,
			Length:  utf8.RuneCountInString(content),
			Metadata: map[string]interface{}{
				"strategy": "markdown",
				"type":     "remaining",
			},
		})
	}

	return chunks
}

func (c *TextChunker) fixedChunk(text string) []Chunk {
	runes := []rune(text)
	var chunks []Chunk
	index := 0

	for i := 0; i < len(runes); i += c.ChunkSize {
		end := i + c.ChunkSize
		if end > len(runes) {
			end = len(runes)
		}

		chunkText := string(runes[i:end])
		chunks = append(chunks, Chunk{
			Content: chunkText,
			Index:   index,
			Length:  end - i,
			Metadata: map[string]interface{}{
				"strategy": "fixed",
				"start":    i,
				"end":      end,
			},
		})
		index++
	}

	return chunks
}

func (c *TextChunker) findSplitPoint(text, separator string) int {
	if separator == "" {
		return c.ChunkSize
	}

	pos := strings.Index(text, separator)
	if pos == -1 || pos > c.ChunkSize {
		return -1
	}
	return pos + len(separator)
}

func (c *TextChunker) runeIndexToByte(text string, runeIndex int) int {
	byteIndex := 0
	for count := 0; count < runeIndex && byteIndex < len(text); count++ {
		_, size := utf8.DecodeRuneInString(text[byteIndex:])
		byteIndex += size
	}
	return byteIndex
}

type ChunkerManager struct {
	mu       sync.RWMutex
	chunkers map[ChunkingStrategy]*TextChunker
	// 用户可配置的覆盖（空值表示按 mimeType 自动选择）
	overrideStrategy ChunkingStrategy
	overrideSize     int
	overrideOverlap  int
}

func NewChunkerManager() *ChunkerManager {
	return &ChunkerManager{
		chunkers: map[ChunkingStrategy]*TextChunker{
			ChunkingRecursive: NewTextChunker(ChunkingRecursive),
			ChunkingToken:     NewTextChunker(ChunkingToken),
			ChunkingMarkdown:  NewTextChunker(ChunkingMarkdown),
			ChunkingFixed:     NewTextChunker(ChunkingFixed),
		},
	}
}

func (m *ChunkerManager) Chunker(strategy ChunkingStrategy) *TextChunker {
	if chunker, exists := m.chunkers[strategy]; exists {
		return chunker
	}
	return m.chunkers[ChunkingRecursive]
}

// GetConfig 返回当前分块配置（策略、块大小、重叠长度）
func (m *ChunkerManager) GetConfig() (strategy string, chunkSize, overlap int) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.overrideStrategy != "" {
		chunker := m.chunkers[m.overrideStrategy]
		size, overlapVal := m.overrideSize, m.overrideOverlap
		if chunker != nil && size <= 0 {
			size = chunker.ChunkSize
		}
		if chunker != nil && overlapVal < 0 {
			overlapVal = chunker.ChunkOverlap
		}
		return string(m.overrideStrategy), size, overlapVal
	}
	return string(ChunkingRecursive), 512, 50
}

// UpdateConfig 动态更新分块策略和参数，重建对应策略的 chunker
func (m *ChunkerManager) UpdateConfig(strategy ChunkingStrategy, chunkSize, overlap int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.overrideStrategy = strategy
	m.overrideSize = chunkSize
	m.overrideOverlap = overlap

	if strategy == "" {
		return
	}

	chunker := NewTextChunker(strategy)
	if chunkSize > 0 {
		chunker.ChunkSize = chunkSize
	}
	if overlap >= 0 {
		chunker.ChunkOverlap = overlap
	}
	m.chunkers[strategy] = chunker
}

func (m *ChunkerManager) ChunkDocument(content, mimeType string) []Chunk {
	m.mu.RLock()
	if m.overrideStrategy != "" {
		chunker := m.chunkers[m.overrideStrategy]
		m.mu.RUnlock()
		if chunker != nil {
			return chunker.ChunkText(content)
		}
	} else {
		m.mu.RUnlock()
	}

	strategy := m.selectStrategy(mimeType)
	chunker := m.Chunker(strategy)
	return chunker.ChunkText(content)
}

func (m *ChunkerManager) selectStrategy(mimeType string) ChunkingStrategy {
	switch {
	case strings.Contains(mimeType, "markdown"):
		return ChunkingMarkdown
	case strings.Contains(mimeType, "text/plain"):
		return ChunkingToken
	default:
		return ChunkingRecursive
	}
}

type TextPreprocessor struct{}

func NewTextPreprocessor() *TextPreprocessor {
	return &TextPreprocessor{}
}

func (p *TextPreprocessor) Clean(text string) string {
	text = whitespaceRegex.ReplaceAllString(text, " ")
	text = removeCharsRegex.ReplaceAllString(text, "")
	text = whitespaceRegex.ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}

func (p *TextPreprocessor) Normalize(text string) string {
	replacer := strings.NewReplacer(
		"，", ",",
		"。", ".",
		"！", "!",
		"？", "?",
		"；", ";",
		"：", ":",
	)
	return replacer.Replace(text)
}

func (p *TextPreprocessor) SplitSentences(text string) []string {
	sentences := sentenceRegex.Split(text, -1)
	var result []string
	for _, s := range sentences {
		s = strings.TrimSpace(s)
		if len(s) > 0 {
			result = append(result, s)
		}
	}
	return result
}
