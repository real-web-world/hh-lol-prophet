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
