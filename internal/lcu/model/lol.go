package model

// 基础类型别名。
type (
	GameMode             string
	GameQueueID          int
	GameQueueType        string
	GameStatus           string
	RankTier             string
	GameType             string
	Spell                int
	Champion             int
	Lane                 string
	ChampionRole         string
	GameFlow             string
	MapID                int
	TeamID               int
	TeamIDStr            string
	PlatformId           string
	ChampSelectPatchType string
	ConversationMsgType  string
	Availability         string
)

const (
	GameWin  = "Win"
	GameFail = "Fail"
)

// 游戏状态。
const (
	GameStatusInQueue        GameStatus = "inQueue"
	GameStatusInGame         GameStatus = "inGame"
	GameStatusChampionSelect GameStatus = "championSelect"
	GameStatusOutOfGame      GameStatus = "outOfGame"
)

// GameFlow 阶段。
const (
	GameFlowChampionSelect GameFlow = "ChampSelect"
	GameFlowReadyCheck     GameFlow = "ReadyCheck"
	GameFlowInProgress     GameFlow = "InProgress"
	GameFlowMatchmaking    GameFlow = "Matchmaking"
	GameFlowNone           GameFlow = "None"
)

// 队列 ID。
const (
	NormalQueueID   GameQueueID = 430
	RankSoloQueueID GameQueueID = 420
	RankFlexQueueID GameQueueID = 440
	ARAMQueueID     GameQueueID = 450
	URFQueueID      GameQueueID = 900
	CheeryQueueID   GameQueueID = 1700
	// 海克斯大乱斗（ARAM: Mayhem）匹配队列 ID，来源 CommunityDragon queues.json（kARAM）。
	// 2400/2401/2403/2405 为 PvP 海克斯大乱斗变体，2450 为经典海斗（ARAM: Mayhem Classic-ish），默认均计入；
	// 2410 为海克斯大乱斗锦标赛，3240/3270/3280 为自定义，默认不计入评分。
	ARAMMayhemQueueID        GameQueueID = 2400
	ARAMMayhemClassicQueueID GameQueueID = 2450
	// 经典模式（League Classic）5v5 队列 ID（默认计入评分）：
	// 4300 = 5v5 Jade / 5v5 Classic，4310 = Classic 5v5（JADE）；
	// 4320 为经典模式人机（Co-op vs. AI），3260/3262 为经典模式自定义，均默认不计入。
	ClassicQueueID     GameQueueID = 4300
	ClassicJadeQueueID GameQueueID = 4310
)

// 队伍 ID。
const (
	TeamIDNone    TeamID    = 0
	TeamIDBlue    TeamID    = 100
	TeamIDRed     TeamID    = 200
	TeamIDStrNone TeamIDStr = ""
	TeamIDStrBlue TeamIDStr = "100"
	TeamIDStrRed  TeamIDStr = "200"
)

// 位置（修复原 LaneTop 与 LaneJungle 均为 "JUNGLE" 的问题）。
const (
	LaneTop    Lane = "TOP"
	LaneJungle Lane = "JUNGLE"
	LaneMiddle Lane = "MIDDLE"
	LaneBottom Lane = "BOTTOM"
)

// 角色。
const (
	ChampionRoleSolo    ChampionRole = "SOLE"
	ChampionRoleSupport ChampionRole = "DUO_SUPPORT"
	ChampionRoleADC     ChampionRole = "DUO_CARRY"
	ChampionRoleNone    ChampionRole = "NONE"
)

const (
	AvailabilityOffline Availability = "offline"
)
