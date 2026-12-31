package lcu

import "testing"

func TestParseEvent(t *testing.T) {
	cases := []struct {
		name     string
		msg      string
		wantURI  string
		wantData string
		wantErr  bool
	}{
		{
			name:     "正常事件",
			msg:      `[8,"OnJsonApiEvent",{"uri":"/lol-gameflow/v1/gameflow-phase","data":"ChampionSelect"}]`,
			wantURI:  "/lol-gameflow/v1/gameflow-phase",
			wantData: `"ChampionSelect"`,
		},
		{
			name:     "带空白字符",
			msg:      " [ 8 , \"OnJsonApiEvent\" , { \"uri\" : \"/lol-champ-select/v1/session\" , \"data\" : {\"a\":1} } ] ",
			wantURI:  "/lol-champ-select/v1/session",
			wantData: `{"a":1}`,
		},
		{
			name: "订阅确认帧",
			msg:  `[5,"OnJsonApiEvent"]`,
		},
		{
			name: "其它事件类型",
			msg:  `[8,"OtherEvent",{"uri":"/x","data":{}}]`,
		},
		{
			name:    "非法 JSON",
			msg:     `[8,"OnJsonApiEvent"`,
			wantErr: true,
		},
		{
			name:    "data 非法",
			msg:     `[8,"OnJsonApiEvent",{"uri":"/x","data":"unterminated}]`,
			wantErr: true,
		},
	}
	for _, c := range cases {
		ev, err := parseEvent([]byte(c.msg))
		if c.wantErr {
			if err == nil {
				t.Errorf("%s: 应返回错误", c.name)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: 解析失败: %v", c.name, err)
			continue
		}
		if ev.URI != c.wantURI {
			t.Errorf("%s: URI = %q, want %q", c.name, ev.URI, c.wantURI)
		}
		if c.wantData != "" && string(ev.Data) != c.wantData {
			t.Errorf("%s: Data = %s, want %s", c.name, ev.Data, c.wantData)
		}
	}
}
