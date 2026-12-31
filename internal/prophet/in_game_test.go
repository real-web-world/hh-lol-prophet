package prophet

import (
	"testing"

	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
)

func TestSplitTeams(t *testing.T) {
	session := &model.GameFlowSession{}
	session.GameData.TeamOne = []model.GameFlowSessionTeamUser{{SummonerId: 1}, {SummonerId: 2}, {SummonerId: 3}}
	session.GameData.TeamTwo = []model.GameFlowSessionTeamUser{{SummonerId: 4}, {SummonerId: 5}}

	self, enemy := splitTeams(2, session)
	if len(self) != 3 || len(enemy) != 2 || self[0] != 1 || enemy[0] != 4 {
		t.Fatalf("己方在一队时分队异常: self=%v enemy=%v", self, enemy)
	}

	self, enemy = splitTeams(5, session)
	if len(self) != 2 || len(enemy) != 3 || self[0] != 4 || enemy[0] != 1 {
		t.Fatalf("己方在二队时分队异常: self=%v enemy=%v", self, enemy)
	}

	if self, enemy := splitTeams(99, session); self != nil || enemy != nil {
		t.Fatalf("召唤师不在任意队伍应返回 nil: self=%v enemy=%v", self, enemy)
	}

	session.GameData.TeamTwo = append(session.GameData.TeamTwo, model.GameFlowSessionTeamUser{SummonerId: 0})
	if self, enemy := splitTeams(1, session); self != nil || enemy != nil {
		t.Fatalf("存在非法召唤师 ID 应返回 nil: self=%v enemy=%v", self, enemy)
	}
}
