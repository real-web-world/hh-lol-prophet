package jsonx

import (
	"bytes"
	"testing"
)

func TestUnmarshalCaseInsensitive(t *testing.T) {
	var dst struct {
		SummonerID int64  `json:"summonerId"`
		Name       string `json:"name"`
	}
	if err := Unmarshal([]byte(`{"SUMMONERID":42,"NAME":"buff"}`), &dst); err != nil {
		t.Fatal(err)
	}
	if dst.SummonerID != 42 || dst.Name != "buff" {
		t.Fatalf("unexpected result: %+v", dst)
	}
}

func TestUnmarshalRejectsDuplicateNames(t *testing.T) {
	var dst struct {
		A int `json:"a"`
	}
	if err := Unmarshal([]byte(`{"a":1,"a":2}`), &dst); err == nil {
		t.Fatal("expected duplicate name error")
	}
}

func TestRawAndMarshalIndent(t *testing.T) {
	src := struct {
		Data Raw `json:"data"`
	}{Data: Raw(`{"ok":true}`)}
	bts, err := MarshalIndent(src, "  ")
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"data\": {\n    \"ok\": true\n  }\n}"
	if string(bts) != want {
		t.Fatalf("got %q, want %q", bts, want)
	}
}

func TestMarshalWrite(t *testing.T) {
	var buf bytes.Buffer
	if err := MarshalWrite(&buf, struct {
		Msg string `json:"msg,omitempty"`
	}{Msg: "hi"}); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); got != `{"msg":"hi"}` {
		t.Fatalf("got %q", got)
	}
}
