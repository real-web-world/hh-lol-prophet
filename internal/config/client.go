package config

import "errors"

// ClientUserConf 用户级可配置选项，持久化到 prophet.data。
type ClientUserConf struct {
	AutoAcceptGame                 bool      `json:"autoAcceptGame"`
	AutoPickChampID                int       `json:"autoPickChampID"`
	AutoBanChampID                 int       `json:"autoBanChampID"`
	AutoSendTeamHorse              bool      `json:"autoSendTeamHorse"`
	ShouldSendSelfHorse            bool      `json:"shouldSendSelfHorse"`
	HorseNameConf                  [6]string `json:"horseNameConf"`
	ChooseSendHorseMsg             [6]bool   `json:"chooseSendHorseMsg"`
	ChooseChampSendMsgDelaySec     int       `json:"chooseChampSendMsgDelaySec"`
	ShouldInGameSaveMsgToClipBoard bool      `json:"shouldInGameSaveMsgToClipBoard"`
	ShouldAutoOpenBrowser          *bool     `json:"shouldAutoOpenBrowser"`
}

// UpdateClientUserConfReq 增量更新请求，nil 字段表示不修改。
type UpdateClientUserConfReq struct {
	AutoAcceptGame                 *bool      `json:"autoAcceptGame"`
	AutoPickChampID                *int       `json:"autoPickChampID"`
	AutoBanChampID                 *int       `json:"autoBanChampID"`
	AutoSendTeamHorse              *bool      `json:"autoSendTeamHorse"`
	ShouldSendSelfHorse            *bool      `json:"shouldSendSelfHorse"`
	HorseNameConf                  *[6]string `json:"horseNameConf"`
	ChooseSendHorseMsg             *[6]bool   `json:"chooseSendHorseMsg"`
	ChooseChampSendMsgDelaySec     *int       `json:"chooseChampSendMsgDelaySec"`
	ShouldInGameSaveMsgToClipBoard *bool      `json:"shouldInGameSaveMsgToClipBoard"`
	ShouldAutoOpenBrowser          *bool      `json:"shouldAutoOpenBrowser"`
}

// DefaultClientUserConf 返回默认用户配置（深拷贝语义）。
func DefaultClientUserConf() ClientUserConf {
	// 默认自动打开界面：Windows 下为 WebView2 窗口，其它平台降级为浏览器。
	autoOpen := true
	return ClientUserConf{
		AutoAcceptGame:                 false,
		AutoPickChampID:                0,
		AutoBanChampID:                 0,
		AutoSendTeamHorse:              true,
		ShouldSendSelfHorse:            true,
		HorseNameConf:                  [6]string{"通天代", "小代", "上等马", "中等马", "下等马", "牛马"},
		ChooseSendHorseMsg:             [6]bool{true, true, true, true, true, true},
		ChooseChampSendMsgDelaySec:     3,
		ShouldInGameSaveMsgToClipBoard: true,
		ShouldAutoOpenBrowser:          &autoOpen,
	}
}

// Validate 校验用户配置合法性。
func (c ClientUserConf) Validate() error {
	for _, name := range c.HorseNameConf {
		if name == "" {
			return errors.New("马匹名称不能为空")
		}
	}
	if c.ChooseChampSendMsgDelaySec < 0 {
		return errors.New("发送延迟不能为负数")
	}
	return nil
}

// Apply 将增量更新应用到副本并返回新配置，不修改接收者。
func (c ClientUserConf) Apply(req UpdateClientUserConfReq) ClientUserConf {
	out := c
	if req.AutoAcceptGame != nil {
		out.AutoAcceptGame = *req.AutoAcceptGame
	}
	if req.AutoPickChampID != nil {
		out.AutoPickChampID = *req.AutoPickChampID
	}
	if req.AutoBanChampID != nil {
		out.AutoBanChampID = *req.AutoBanChampID
	}
	if req.AutoSendTeamHorse != nil {
		out.AutoSendTeamHorse = *req.AutoSendTeamHorse
	}
	if req.ShouldSendSelfHorse != nil {
		out.ShouldSendSelfHorse = *req.ShouldSendSelfHorse
	}
	if req.HorseNameConf != nil {
		out.HorseNameConf = *req.HorseNameConf
	}
	if req.ChooseSendHorseMsg != nil {
		out.ChooseSendHorseMsg = *req.ChooseSendHorseMsg
	}
	if req.ChooseChampSendMsgDelaySec != nil {
		out.ChooseChampSendMsgDelaySec = *req.ChooseChampSendMsgDelaySec
	}
	if req.ShouldInGameSaveMsgToClipBoard != nil {
		out.ShouldInGameSaveMsgToClipBoard = *req.ShouldInGameSaveMsgToClipBoard
	}
	if req.ShouldAutoOpenBrowser != nil {
		v := *req.ShouldAutoOpenBrowser
		out.ShouldAutoOpenBrowser = &v
	}
	return out
}
