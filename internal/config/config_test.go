package config

import "testing"

func TestDefaultConfigDeepCopy(t *testing.T) {
	a := DefaultConfig()
	b := DefaultConfig()
	a.App.CalcScore.StrReplaceMap["0"] = "changed"
	a.App.CalcScore.AllowQueueIDList[0] = 999
	a.Client.HorseNameConf[0] = "changed"
	if b.App.CalcScore.StrReplaceMap["0"] == "changed" {
		t.Fatal("默认配置 map 被共享")
	}
	if b.App.CalcScore.AllowQueueIDList[0] == 999 {
		t.Fatal("默认配置 slice 被共享")
	}
	if b.Client.HorseNameConf[0] == "changed" {
		t.Fatal("默认配置数组被共享")
	}
}

func TestClientUserConfApply(t *testing.T) {
	base := DefaultClientUserConf()
	auto := true
	delay := 8
	updated := base.Apply(UpdateClientUserConfReq{
		AutoAcceptGame:             &auto,
		ChooseChampSendMsgDelaySec: &delay,
	})
	if base.AutoAcceptGame || base.ChooseChampSendMsgDelaySec != 3 {
		t.Fatal("Apply 不应修改原配置")
	}
	if !updated.AutoAcceptGame || updated.ChooseChampSendMsgDelaySec != 8 {
		t.Fatal("Apply 未正确应用增量更新")
	}
}

func TestClientUserConfValidate(t *testing.T) {
	c := DefaultClientUserConf()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.HorseNameConf[2] = ""
	if err := c.Validate(); err == nil {
		t.Fatal("空马匹名称应校验失败")
	}
}

func TestWebViewDefaults(t *testing.T) {
	wv := DefaultConfig().App.WebView
	if !wv.EnableGUI || wv.IndexUrl == "" || wv.Title == "" || wv.Width == 0 || wv.Height == 0 {
		t.Fatal("WebView GUI 默认配置不完整")
	}
	if !*DefaultClientUserConf().ShouldAutoOpenBrowser {
		t.Fatal("默认应自动打开界面")
	}
}

func TestMode(t *testing.T) {
	if !ModeDebug.IsDebug() || !ModeProd.IsProd() {
		t.Fatal("模式判断错误")
	}
}
