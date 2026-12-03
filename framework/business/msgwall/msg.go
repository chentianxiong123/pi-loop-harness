// Package msgwall 留言板示例业务：展示从 JSON 请求抽象业务规则的写法。
// 纯函数层：只含业务规则，不碰 HTTP、数据库或序列化。
package msgwall

import (
	"errors"
	"strings"
	"time"
)

// MaxBody 一条留言的最大长度。
const MaxBody = 500

// Message 一条留言（业务形状）。
type Message struct {
	ID     int64     `json:"id"`
	Author string    `json:"author"`
	Body   string    `json:"body"`
	At     time.Time `json:"created_at"`
}

// New 校验并构造一条留言。纯函数：时间由调用方传入（数据层填时），保证本层无副作用。
func New(author, body string, at time.Time) (Message, error) {
	a := strings.TrimSpace(author)
	b := strings.TrimSpace(body)
	if a == "" {
		return Message{}, errors.New("author is required")
	}
	if b == "" {
		return Message{}, errors.New("body is required")
	}
	if len(b) > MaxBody {
		return Message{}, errors.New("body too long")
	}
	return Message{Author: a, Body: b, At: at}, nil
}
