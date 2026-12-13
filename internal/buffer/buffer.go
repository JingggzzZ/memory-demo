package buffer

import (
	"fmt"
	"unicode"
)

// Message 是对话中的一条消息。
type Message struct {
	Role    string
	Content string
}

const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// TokenCounter 估算一段文本占用的 token 数。
type TokenCounter interface {
	Count(s string) int
}

// ApproxCounter 按字符类型近似估算：CJK 约 1 token/字，其余约 0.25 token/字符。
// 以 4 个单位为 1 token 累加，避免浮点运算。
type ApproxCounter struct{}

func (ApproxCounter) Count(s string) int {
	units := 0
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			units += 4
		} else {
			units++
		}
	}
	return (units + 3) / 4
}

// Buffer 维护一个同时受 token 预算和消息条数约束的滑动窗口。
type Buffer struct {
	maxTokens int
	maxLen    int
	counter   TokenCounter
	msgs      []Message
}

// New 创建 Buffer。maxTokens 与 maxLen 必须为正数，否则返回错误。
func New(maxTokens int, maxLen int, counter TokenCounter) (*Buffer, error) {
	if maxTokens <= 0 {
		return nil, fmt.Errorf("buffer: maxTokens must be positive, got %d", maxTokens)
	}
	if maxLen <= 0 {
		return nil, fmt.Errorf("buffer: maxLen must be positive, got %d", maxLen)
	}
	if counter == nil {
		counter = ApproxCounter{}
	}
	return &Buffer{maxTokens: maxTokens, maxLen: maxLen, counter: counter}, nil
}

// Add 追加消息并裁剪到预算与长度限制内。裁剪时丢弃最早的非 system 消息，
// system 消息始终保留——丢弃它等于让模型忘记自己的角色约束。
func (b *Buffer) Add(m Message) {
	b.msgs = append(b.msgs, m)
	b.trim()
}

// Messages 返回当前窗口内容的副本。
func (b *Buffer) Messages() []Message {
	out := make([]Message, len(b.msgs))
	copy(out, b.msgs)
	return out
}

// Tokens 返回当前窗口占用的 token 数。
func (b *Buffer) Tokens() int {
	total := 0
	for _, m := range b.msgs {
		total += b.counter.Count(m.Content)
	}
	return total
}

func (b *Buffer) trim() {
	for b.Tokens() > b.maxTokens || len(b.msgs) > b.maxLen {
		idx := b.firstNonSystem()
		if idx < 0 {
			// system 永不丢弃，优先于两项限制：
			// 只剩 system 消息时，即使超限也保留。
			return
		}
		b.msgs = append(b.msgs[:idx], b.msgs[idx+1:]...)
	}
}

func (b *Buffer) firstNonSystem() int {
	for i, m := range b.msgs {
		if m.Role != RoleSystem {
			return i
		}
	}
	return -1
}
