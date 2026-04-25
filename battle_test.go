package main

import (
	"strings"
	"testing"
)

// ── Mock Logger — captures logs silently ──────────────
type MockLogger struct {
    Logs []string
}

func (m *MockLogger) Log(msg string) {
    m.Logs = append(m.Logs, msg)
}
func (m *MockLogger) LogEvent(event string, data any) {
    m.Logs = append(m.Logs, event)
}
func (m *MockLogger) Contains(s string) bool {
    for _, log := range m.Logs {
        if strings.Contains(log, s) { return true }
    }
    return false
}

// ── Mock Fighter — predictable, controlled ────────────
type MockFighter struct {
    name       string
    hp         int
    attackDmg  int
    attackCalls int
}

func (m *MockFighter) Attack() int          { m.attackCalls++; return m.attackDmg }
func (m *MockFighter) AttackName() string   { return "Mock Strike" }
func (m *MockFighter) TakeDamage(n int)     { m.hp -= n }
func (m *MockFighter) IsAlive() bool         { return m.hp > 0 }
func (m *MockFighter) GetName() string       { return m.name }
func (m *MockFighter) Status() string        { return m.name }

// ── Tests ─────────────────────────────────────────────
func TestHeroWinsWhenEnemyHasLowHP(t *testing.T) {
    logger := &MockLogger{}
    engine := &BattleEngine{Logger: logger}

    hero  := &MockFighter{name: "Hero",  hp: 100, attackDmg: 50}
    enemy := &MockFighter{name: "Enemy", hp: 10,  attackDmg: 5}

    winner := engine.Fight(hero, enemy)

    if winner.GetName() != "Hero" {
        t.Errorf("expected Hero to win, got %s", winner.GetName())
    }
    if !logger.Contains("Hero wins") {
        t.Error("expected win message in logs")
    }
}

func TestAttackIsCalledEachTurn(t *testing.T) {
    logger := &MockLogger{}
    engine := &BattleEngine{Logger: logger}

    hero  := &MockFighter{name: "Hero",  hp: 100, attackDmg: 1}
    enemy := &MockFighter{name: "Enemy", hp: 3,   attackDmg: 1}

    engine.Fight(hero, enemy)

    // Hero attacks 3 times to kill enemy with 3 HP (1 dmg/turn)
    if hero.attackCalls < 3 {
        t.Errorf("expected >= 3 attacks, got %d", hero.attackCalls)
    }
}

// Run with: go test ./... -v