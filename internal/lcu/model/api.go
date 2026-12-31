package model

import "time"

// CommonResp LCU 通用错误响应。
type CommonResp struct {
	ErrorCode  string `json:"errorCode"`
	HttpStatus int    `json:"httpStatus"`
	Message    string `json:"message"`
}

// PerMinDeltas 每 10 分钟差值。
type PerMinDeltas struct {
	Ten    float64 `json:"0-10"`
	Twenty float64 `json:"10-20"`
	Thirty float64 `json:"20-30"`
	Forty  float64 `json:"30-40"`
	Fifty  float64 `json:"40-50"`
	Sixty  float64 `json:"50-60"`
}

// CurrSummoner 当前召唤师简要信息。
type CurrSummoner struct {
	AccountId     int64  `json:"accountId"`
	DisplayName   string `json:"displayName"`
	InternalName  string `json:"internalName"`
	ProfileIconId int    `json:"profileIconId"`
	Puuid         string `json:"puuid"`
	SummonerId    int64  `json:"summonerId"`
	GameName      string `json:"gameName"`
	TagLine       string `json:"tagLine"`
	SummonerLevel int    `json:"summonerLevel"`
}

// GameListResp 战绩列表响应。
type GameListResp struct {
	CommonResp
	AccountID int64    `json:"accountId"`
	Games     GameList `json:"games"`
}

// GameList 战绩列表。
type GameList struct {
	GameBeginDate  string     `json:"gameBeginDate"`
	GameCount      int        `json:"gameCount"`
	GameEndDate    string     `json:"gameEndDate"`
	GameIndexBegin int        `json:"gameIndexBegin"`
	GameIndexEnd   int        `json:"gameIndexEnd"`
	Games          []GameInfo `json:"games"`
}

// GameInfo 战绩列表中的单局概要。
type GameInfo struct {
	GameCreation          int64       `json:"gameCreation"`
	GameCreationDate      time.Time   `json:"gameCreationDate"`
	GameDuration          int         `json:"gameDuration"`
	GameId                int64       `json:"gameId"`
	GameMode              GameMode    `json:"gameMode"`
	GameType              GameType    `json:"gameType"`
	GameVersion           string      `json:"gameVersion"`
	MapId                 int         `json:"mapId"`
	QueueId               GameQueueID `json:"queueId"`
	SeasonId              int         `json:"seasonId"`
	ParticipantIdentities []struct {
		ParticipantId int `json:"participantId"`
		Player        struct {
			AccountId    int64  `json:"accountId"`
			SummonerId   int64  `json:"summonerId"`
			SummonerName string `json:"summonerName"`
			Puuid        string `json:"puuid"`
		} `json:"player"`
	} `json:"participantIdentities"`
	Participants []struct {
		ChampionId    Champion `json:"championId"`
		ParticipantId int      `json:"participantId"`
		TeamId        int      `json:"teamId"`
		Stats         struct {
			Kills   int `json:"kills"`
			Deaths  int `json:"deaths"`
			Assists int `json:"assists"`
		} `json:"stats"`
	} `json:"participants"`
}

// ParticipantPlayer 对局详情中的玩家身份。
type ParticipantPlayer struct {
	AccountId    int64  `json:"accountId"`
	SummonerId   int64  `json:"summonerId"`
	SummonerName string `json:"summonerName"`
	GameName     string `json:"gameName"`
	Puuid        string `json:"puuid"`
	TagLine      string `json:"tagLine"`
}

// ParticipantStats 对局详情中的玩家统计。
type ParticipantStats struct {
	Assists                     int  `json:"assists"`
	Deaths                      int  `json:"deaths"`
	Kills                       int  `json:"kills"`
	FirstBloodAssist            bool `json:"firstBloodAssist"`
	FirstBloodKill              bool `json:"firstBloodKill"`
	GoldEarned                  int  `json:"goldEarned"`
	PentaKills                  int  `json:"pentaKills"`
	QuadraKills                 int  `json:"quadraKills"`
	TripleKills                 int  `json:"tripleKills"`
	TotalDamageDealtToChampions int  `json:"totalDamageDealtToChampions"`
	TotalMinionsKilled          int  `json:"totalMinionsKilled"`
	VisionScore                 int  `json:"visionScore"`
	Win                         bool `json:"win"`
}

// Participant 对局详情中的参与者。
type Participant struct {
	ChampionId    int              `json:"championId"`
	ParticipantId int              `json:"participantId"`
	Spell1Id      int              `json:"spell1Id"`
	Spell2Id      int              `json:"spell2Id"`
	TeamId        TeamID           `json:"teamId"`
	Stats         ParticipantStats `json:"stats"`
	Timeline      struct {
		Lane               Lane         `json:"lane"`
		Role               ChampionRole `json:"role"`
		ParticipantId      int          `json:"participantId"`
		CreepsPerMinDeltas PerMinDeltas `json:"creepsPerMinDeltas"`
	} `json:"timeline"`
}

// GameSummary 单局详细战绩。
type GameSummary struct {
	CommonResp
	GameCreation          int64     `json:"gameCreation"`
	GameCreationDate      time.Time `json:"gameCreationDate"`
	GameDuration          int       `json:"gameDuration"`
	GameId                int64     `json:"gameId"`
	GameMode              GameMode  `json:"gameMode"`
	GameType              GameType  `json:"gameType"`
	GameVersion           string    `json:"gameVersion"`
	MapId                 MapID     `json:"mapId"`
	QueueId               int       `json:"queueId"`
	SeasonId              int       `json:"seasonId"`
	PlatformId            string    `json:"platformId"`
	ParticipantIdentities []struct {
		ParticipantId int               `json:"participantId"`
		Player        ParticipantPlayer `json:"player"`
	} `json:"participantIdentities"`
	Participants []Participant `json:"participants"`
}

// Conversation 聊天会话。
type Conversation struct {
	Id   string     `json:"id"`
	Type GameStatus `json:"type"`
	Name string     `json:"name"`
}

// ConversationMsg 聊天消息。
type ConversationMsg struct {
	Body           string              `json:"body"`
	FromSummonerId int64               `json:"fromSummonerId"`
	Id             string              `json:"id"`
	Timestamp      time.Time           `json:"timestamp"`
	Type           ConversationMsgType `json:"type"`
}

// Summoner 召唤师信息。
type Summoner struct {
	CommonResp
	AccountId     int64  `json:"accountId"`
	GameName      string `json:"gameName"`
	TagLine       string `json:"tagLine"`
	DisplayName   string `json:"displayName"`
	ProfileIconId int    `json:"profileIconId"`
	Puuid         string `json:"puuid"`
	SummonerId    int64  `json:"summonerId"`
	SummonerLevel int    `json:"summonerLevel"`
}

// SummonerProfileData 当前登录召唤师的聊天资料。
type SummonerProfileData struct {
	CommonResp
	GameName   string `json:"gameName"`
	GameTag    string `json:"gameTag"`
	Icon       int    `json:"icon"`
	Name       string `json:"name"`
	Puuid      string `json:"puuid"`
	SummonerId int64  `json:"summonerId"`
	Lol        struct {
		Level string `json:"level"`
		Puuid string `json:"puuid"`
	} `json:"lol"`
}

// UpdateSummonerProfileData 更新聊天资料请求。
type UpdateSummonerProfileData struct {
	Availability Availability `json:"availability,omitempty"`
}

// ChampSelectSessionInfo 选人会话。
type ChampSelectSessionInfo struct {
	CommonResp
	LocalPlayerCellId int `json:"localPlayerCellId"`
	Actions           [][]struct {
		ActorCellId  int                  `json:"actorCellId"`
		ChampionId   int                  `json:"championId"`
		Completed    bool                 `json:"completed"`
		Id           int                  `json:"id"`
		IsAllyAction bool                 `json:"isAllyAction"`
		IsInProgress bool                 `json:"isInProgress"`
		PickTurn     int                  `json:"pickTurn"`
		Type         ChampSelectPatchType `json:"type"`
	} `json:"actions"`
}

// GameFlowSessionTeamUser 游戏会话成员。
type GameFlowSessionTeamUser struct {
	SummonerId   float64 `json:"summonerId,omitempty"`
	SummonerName string  `json:"summonerName"`
	Puuid        string  `json:"puuid,omitempty"`
}

// GameFlowSession 游戏流程会话。
type GameFlowSession struct {
	CommonResp
	Phase    GameFlow `json:"phase"`
	GameData struct {
		SpectatorsAllowed bool                      `json:"spectatorsAllowed"`
		TeamOne           []GameFlowSessionTeamUser `json:"teamOne"`
		TeamTwo           []GameFlowSessionTeamUser `json:"teamTwo"`
	} `json:"gameData"`
}
