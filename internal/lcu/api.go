package lcu

import (
	"context"
	"fmt"
	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/time/rate"

	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
)

const (
	JoinedRoomMsg             = "joined_room"
	ConversationMsgTypeSystem = model.ConversationMsgType("system")
	ChampSelectPatchTypePick  = model.ChampSelectPatchType("pick")
	ChampSelectPatchTypeBan   = model.ChampSelectPatchType("ban")
)

var gameSummaryLimiter = rate.NewLimiter(rate.Every(time.Second/50), 50)

// GetSummonerProfile 获取当前登录召唤师资料。
func (c *Client) GetSummonerProfile(ctx context.Context) (*model.SummonerProfileData, error) {
	bts, err := c.req(ctx, httpGet, "/lol-chat/v1/me", nil)
	if err != nil {
		return nil, err
	}
	data := &model.SummonerProfileData{}
	if err := jsonx.Unmarshal(bts, data); err != nil {
		return nil, err
	}
	if err := checkCommonResp(bts); err != nil {
		return nil, err
	}
	if data.SummonerId == 0 {
		return nil, fmt.Errorf("获取当前召唤师失败")
	}
	return data, nil
}

// ListGamesByPUUID 查询指定账号最近战绩。
func (c *Client) ListGamesByPUUID(ctx context.Context, puuid string, begin, limit int) (*model.GameListResp, error) {
	path := fmt.Sprintf("/lol-match-history/v1/products/lol/%s/matches?begIndex=%d&endIndex=%d",
		url.PathEscape(puuid), begin, begin+limit)
	bts, err := c.req(ctx, httpGet, path, nil)
	if err != nil {
		return nil, err
	}
	data := &model.GameListResp{}
	if err := jsonx.Unmarshal(bts, data); err != nil {
		return nil, err
	}
	if err := checkCommonResp(bts); err != nil {
		return nil, err
	}
	return data, nil
}

// QueryGameSummary 查询单局详细战绩（带全局限流）。
func (c *Client) QueryGameSummary(ctx context.Context, gameID int64) (*model.GameSummary, error) {
	if err := gameSummaryLimiter.Wait(ctx); err != nil {
		return nil, err
	}
	bts, err := c.req(ctx, httpGet, fmt.Sprintf("/lol-match-history/v1/games/%d", gameID), nil)
	if err != nil {
		return nil, err
	}
	data := &model.GameSummary{}
	if err := jsonx.Unmarshal(bts, data); err != nil {
		return nil, err
	}
	if err := checkCommonResp(bts); err != nil {
		return nil, err
	}
	return data, nil
}

// GetCurrConversationID 获取当前选人聊天会话 ID。
func (c *Client) GetCurrConversationID(ctx context.Context) (string, error) {
	bts, err := c.req(ctx, httpGet, "/lol-chat/v1/conversations", nil)
	if err != nil {
		return "", err
	}
	list := make([]model.Conversation, 0, 4)
	if err := jsonx.Unmarshal(bts, &list); err != nil {
		return "", err
	}
	for _, conv := range list {
		if conv.Type == model.GameStatusChampionSelect {
			return conv.Id, nil
		}
	}
	return "", fmt.Errorf("当前不在英雄选择阶段")
}

// ListConversationMsg 获取会话消息列表。
func (c *Client) ListConversationMsg(ctx context.Context, conversationID string) ([]model.ConversationMsg, error) {
	bts, err := c.req(ctx, httpGet, fmt.Sprintf("/lol-chat/v1/conversations/%s/messages",
		url.PathEscape(conversationID)), nil)
	if err != nil {
		return nil, err
	}
	list := make([]model.ConversationMsg, 0, 10)
	if err := jsonx.Unmarshal(bts, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// SendConversationMsg 发送聊天消息。
func (c *Client) SendConversationMsg(ctx context.Context, msg, conversationID string) error {
	body := struct {
		Body string `json:"body"`
		Type string `json:"type"`
	}{Body: msg, Type: "chat"}
	_, err := c.req(ctx, httpPost, fmt.Sprintf("/lol-chat/v1/conversations/%s/messages",
		url.PathEscape(conversationID)), body)
	return err
}

// ListSummoner 批量查询召唤师信息。
func (c *Client) ListSummoner(ctx context.Context, summonerIDList []int64) ([]model.Summoner, error) {
	idStrList := make([]string, 0, len(summonerIDList))
	for _, id := range summonerIDList {
		idStrList = append(idStrList, strconv.FormatInt(id, 10))
	}
	bts, err := c.req(ctx, httpGet, "/lol-summoner/v2/summoners?ids=["+strings.Join(idStrList, ",")+"]", nil)
	if err != nil {
		return nil, err
	}
	if len(bts) > 0 && bts[0] == '[' {
		list := make([]model.Summoner, 0, len(summonerIDList))
		if err := jsonx.Unmarshal(bts, &list); err != nil {
			return nil, err
		}
		return list, nil
	}
	if err := checkCommonResp(bts); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("查询召唤师信息失败")
}

// QuerySummonerByName 按名称查询召唤师。
func (c *Client) QuerySummonerByName(ctx context.Context, name string) (*model.Summoner, error) {
	bts, err := c.req(ctx, httpGet, "/lol-summoner/v1/summoners?name="+url.QueryEscape(name), nil)
	if err != nil {
		return nil, err
	}
	data := &model.Summoner{}
	if err := jsonx.Unmarshal(bts, data); err != nil {
		return nil, err
	}
	if err := checkCommonResp(bts); err != nil {
		return nil, err
	}
	return data, nil
}

// AcceptGame 接受对局。
func (c *Client) AcceptGame(ctx context.Context) error {
	_, err := c.req(ctx, httpPost, "/lol-matchmaking/v1/ready-check/accept", nil)
	return err
}

// GetChampSelectSession 获取选人会话。
func (c *Client) GetChampSelectSession(ctx context.Context) (*model.ChampSelectSessionInfo, error) {
	bts, err := c.req(ctx, httpGet, "/lol-champ-select/v1/session", nil)
	if err != nil {
		return nil, err
	}
	data := &model.ChampSelectSessionInfo{}
	if err := jsonx.Unmarshal(bts, data); err != nil {
		return nil, err
	}
	if err := checkCommonResp(bts); err != nil {
		return nil, err
	}
	return data, nil
}

func (c *Client) champSelectPatchAction(ctx context.Context, championID, actionID int,
	patchType *model.ChampSelectPatchType, completed *bool,
) error {
	body := struct {
		Completed  *bool                       `json:"completed,omitempty"`
		Type       *model.ChampSelectPatchType `json:"type,omitempty"`
		ChampionID int                         `json:"championId"`
	}{Completed: completed, Type: patchType, ChampionID: championID}
	bts, err := c.req(ctx, httpPatch, fmt.Sprintf("/lol-champ-select/v1/session/actions/%d", actionID), body)
	if err != nil {
		return err
	}
	if len(bts) == 0 {
		return nil
	}
	return checkCommonResp(bts)
}

// PrePickChampion 预选英雄。
func (c *Client) PrePickChampion(ctx context.Context, championID, actionID int) error {
	return c.champSelectPatchAction(ctx, championID, actionID, nil, nil)
}

// PickChampion 选择英雄。
func (c *Client) PickChampion(ctx context.Context, championID, actionID int) error {
	patchType := ChampSelectPatchTypePick
	completed := true
	return c.champSelectPatchAction(ctx, championID, actionID, &patchType, &completed)
}

// BanChampion 禁用英雄。
func (c *Client) BanChampion(ctx context.Context, championID, actionID int) error {
	patchType := ChampSelectPatchTypeBan
	completed := true
	return c.champSelectPatchAction(ctx, championID, actionID, &patchType, &completed)
}

// QueryGameFlowSession 查询游戏流程会话。
func (c *Client) QueryGameFlowSession(ctx context.Context) (*model.GameFlowSession, error) {
	bts, err := c.req(ctx, httpGet, "/lol-gameflow/v1/session", nil)
	if err != nil {
		return nil, err
	}
	data := &model.GameFlowSession{}
	if err := jsonx.Unmarshal(bts, data); err != nil {
		return nil, err
	}
	if err := checkCommonResp(bts); err != nil {
		return nil, err
	}
	return data, nil
}
