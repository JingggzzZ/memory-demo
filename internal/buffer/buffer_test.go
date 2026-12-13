package buffer

import "testing"

func newBuffer(t *testing.T, maxTokens, maxLen int) *Buffer {
	t.Helper()
	b, err := New(maxTokens, maxLen, nil)
	if err != nil {
		t.Fatalf("New(%d, %d) 返回意外错误: %v", maxTokens, maxLen, err)
	}
	return b
}

func TestNewRejectsNonPositiveLimits(t *testing.T) {
	cases := []struct {
		name      string
		maxTokens int
		maxLen    int
	}{
		{"maxTokens 为 0", 0, 10},
		{"maxTokens 为负数", -1, 10},
		{"maxLen 为 0", 20, 0},
		{"maxLen 为负数", 20, -1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := New(c.maxTokens, c.maxLen, nil); err == nil {
				t.Fatalf("应返回错误，实际 err 为 nil")
			}
		})
	}
}

func TestTrimKeepsSystemAndNewest(t *testing.T) {
	b := newBuffer(t, 20, 10)
	b.Add(Message{Role: RoleSystem, Content: "你是一个助手"})
	b.Add(Message{Role: RoleUser, Content: "第一批很长的用户消息内容"})
	b.Add(Message{Role: RoleAssistant, Content: "第一批很长的助手回复内容"})
	b.Add(Message{Role: RoleUser, Content: "最新问题"})

	got := b.Messages()
	if got[0].Role != RoleSystem {
		t.Fatalf("system 消息被丢弃")
	}
	if got[len(got)-1].Content != "最新问题" {
		t.Fatalf("最新消息被丢弃: %q", got[len(got)-1].Content)
	}
	if b.Tokens() > 20 {
		t.Fatalf("超出预算: %d", b.Tokens())
	}
	if len(b.msgs) > 10 {
		t.Fatalf("超出窗口最大长度: %d", len(b.msgs))
	}
}

// 预算放到足够大，确保裁剪只能由 maxLen 触发。
func TestTrimByMaxLen(t *testing.T) {
	b := newBuffer(t, 1000, 3)
	b.Add(Message{Role: RoleSystem, Content: "sys"})
	for i := 0; i < 4; i++ {
		b.Add(Message{Role: RoleUser, Content: "msg"})
	}

	got := b.Messages()
	if len(got) != 3 {
		t.Fatalf("窗口长度应为 3，实际 %d", len(got))
	}
	if got[0].Role != RoleSystem {
		t.Fatalf("system 消息被丢弃")
	}
}

// 固化语义：system 永不丢弃优先于 maxLen，所以这里会超出长度限制。
func TestSystemKeptEvenOverMaxLen(t *testing.T) {
	b := newBuffer(t, 1000, 1)
	b.Add(Message{Role: RoleSystem, Content: "sys1"})
	b.Add(Message{Role: RoleSystem, Content: "sys2"})
	b.Add(Message{Role: RoleUser, Content: "hi"})

	got := b.Messages()
	if len(got) != 2 {
		t.Fatalf("应保留 2 条 system，实际 %d 条: %+v", len(got), got)
	}
	for _, m := range got {
		if m.Role != RoleSystem {
			t.Fatalf("应只剩 system 消息，实际: %+v", got)
		}
	}
}
