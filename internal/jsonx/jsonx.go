// Package jsonx 统一封装 Go 1.27 的 encoding/json/v2，集中管理 JSON 语义策略。
//
// v2 默认采用大小写严格匹配并拒绝重复键与非法 UTF-8；LCU 与外部 buff 服务返回的
// 字段大小写不总能保证与结构体 tag 完全一致，因此读路径统一开启大小写不敏感匹配，
// 同时保留 v2 更严格的语法校验与性能优势。
package jsonx

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"io"
)

// Raw 表示一段未经解析的原始 JSON 值，等价于 jsontext.Value。
type Raw = jsontext.Value

// unmarshalOpts 用于兼容外部服务字段名大小写差异。
var unmarshalOpts = []jsonv2.Options{jsonv2.MatchCaseInsensitiveNames(true)}

// Marshal 序列化为 JSON 文本。
func Marshal(v any) ([]byte, error) {
	return jsonv2.Marshal(v)
}

// Unmarshal 解析 JSON 文本，对字段名做大小写不敏感匹配。
func Unmarshal(b []byte, v any) error {
	return jsonv2.Unmarshal(b, v, unmarshalOpts...)
}

// MarshalWrite 直接向 w 写入 JSON 文本，避免中间 []byte 拷贝。
func MarshalWrite(w io.Writer, v any) error {
	return jsonv2.MarshalWrite(w, v)
}

// MarshalIndent 以指定缩进序列化，等价 v1 的 json.MarshalIndent。
func MarshalIndent(v any, indent string) ([]byte, error) {
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf, jsontext.WithIndent(indent))
	if err := jsonv2.MarshalEncode(enc, v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}
