
# ⚔ Realm of Interfaces

### Build an RPG Battle Engine — Go Interfaces Advanced Project

**Patterns covered:** Interface Composition · Empty Interface & Type Switch · Mock Testing · Polymorphism

---

## Table of Contents

1. [Overview](https://claude.ai/chat/27a5018e-24e2-45ce-99d1-a9035a5874b0#i-overview)
2. [The Interfaces](https://claude.ai/chat/27a5018e-24e2-45ce-99d1-a9035a5874b0#ii-the-interfaces)
3. [Characters](https://claude.ai/chat/27a5018e-24e2-45ce-99d1-a9035a5874b0#iii-characters)
4. [Weapons &amp; Abilities](https://claude.ai/chat/27a5018e-24e2-45ce-99d1-a9035a5874b0#iv-weapons--abilities)
5. [Battle Engine](https://claude.ai/chat/27a5018e-24e2-45ce-99d1-a9035a5874b0#v-battle-engine)
6. [Advanced Patterns](https://claude.ai/chat/27a5018e-24e2-45ce-99d1-a9035a5874b0#vi-advanced-patterns)
7. [Mock Testing](https://claude.ai/chat/27a5018e-24e2-45ce-99d1-a9035a5874b0#vii-mock-testing)
8. [Full main.go](https://claude.ai/chat/27a5018e-24e2-45ce-99d1-a9035a5874b0#viii-full-maingo)

---

## I. Overview

### What You're Building

A turn-based RPG battle engine. Heroes fight enemies. Each character type has unique stats and abilities. Weapons have special effects. The battle engine doesn't care *who* is fighting — it just calls the interface methods.

This is polymorphism in its purest form.

### Project Structure

```
rpg/
├── main.go            ← wire everything together
├── fighter.go         ← Fighter interface (composed)
├── ability.go         ← Ability interface
├── weapon.go          ← Weapon interface
├── warrior.go         ← implements Fighter
├── mage.go            ← implements Fighter
├── rogue.go           ← implements Fighter
├── goblin.go          ← implements Fighter (enemy)
├── battle.go          ← battle engine (uses Fighter)
├── logger.go          ← Logger interface for testing
└── battle_test.go     ← mock Logger, mock Fighter
```

### Character Structs at a Glance

| Character | Fields                                           |
| --------- | ------------------------------------------------ |
| Warrior   | Name string, HP int, Armor int, Weapon Weapon    |
| Mage      | Name string, HP int, Mana int, Spells []Ability  |
| Rogue     | Name string, HP int, Stealth bool, Weapon Weapon |
| Goblin    | Name string, HP int, Rage int                    |

### What You'll Practice

| Pattern               | Where          | Why It Matters                      |
| --------------------- | -------------- | ----------------------------------- |
| Interface composition | fighter.go     | Build big contracts from small ones |
| Polymorphism          | battle.go      | One engine, all character types     |
| Type switch           | battle.go      | Handle special cases per type       |
| Empty interface (any) | logger.go      | Accept truly anything               |
| Mock interfaces       | battle_test.go | Test without real dependencies      |

---

## II. The Interfaces

### Interface Composition — The Key Pattern

Instead of one giant interface, we define small focused interfaces and **compose** them into larger ones. This is the Go way.

```go
// fighter.go
package main

// ── Small, focused interfaces ──────────────────────────

// Attacker can deal damage
type Attacker interface {
    Attack() int       // returns damage dealt
    AttackName() string
}

// Defender can take and block damage
type Defender interface {
    TakeDamage(amount int)
    IsAlive() bool
}

// Identifier has a name and shows its status
type Identifier interface {
    GetName() string
    Status() string
}

// ── Fighter COMPOSES all three ─────────────────────────
// Any type that satisfies Attacker + Defender + Identifier
// automatically satisfies Fighter too.
type Fighter interface {
    Attacker
    Defender
    Identifier
}
```

> 💡 Now `battle.go` only needs to import `Fighter`. But other functions can accept just `Attacker` or just `Defender` if they only need part of the contract. Smaller interfaces = more reusable code.

### Ability & Weapon Interfaces

```go
// ability.go
package main

// Ability is a special attack or spell
type Ability interface {
    Name() string
    Execute(target Defender) string  // returns flavor text
    Cost() int                       // mana/stamina cost
}

// Weapon interface
type Weapon interface {
    WeaponName() string
    Damage() int
    Special() string  // describes special effect
}
```

> **Notice:** `Execute` accepts a `Defender` — not a concrete type. The ability doesn't care if the target is a Warrior, Goblin, or anything else. As long as it can `TakeDamage` and has `IsAlive`, it works.

---

## III. Characters

### 🗡 Warrior

Heavy hitter. High armor. Bonus damage when health is low — rage mechanic.

```go
// warrior.go
package main

import "fmt"

type Warrior struct {
    Name   string
    HP     int
    MaxHP  int
    Armor  int
    Weapon Weapon  // stores a Weapon interface!
}

func (w *Warrior) Attack() int {
    base := w.Weapon.Damage()
    // Rage: +50% damage when below 30% HP
    if w.HP < w.MaxHP/3 {
        base = base * 3 / 2
    }
    return base
}

func (w *Warrior) AttackName() string {
    return fmt.Sprintf("%s Strike", w.Weapon.WeaponName())
}

func (w *Warrior) TakeDamage(amount int) {
    // Armor absorbs some damage
    reduced := amount - w.Armor
    if reduced < 1 { reduced = 1 } // always take at least 1
    w.HP -= reduced
    if w.HP < 0 { w.HP = 0 }
}

func (w *Warrior) IsAlive() bool  { return w.HP > 0 }
func (w *Warrior) GetName() string { return w.Name }

func (w *Warrior) Status() string {
    rage := ""
    if w.HP < w.MaxHP/3 { rage = " [ENRAGED🔥]" }
    return fmt.Sprintf("%s | HP: %d/%d | Armor: %d%s",
        w.Name, w.HP, w.MaxHP, w.Armor, rage)
}
```

### ✨ Mage

Low HP, high burst damage. Uses Ability interface — spells are interchangeable.

```go
// mage.go
package main

import "fmt"

type Mage struct {
    Name   string
    HP     int
    MaxHP  int
    Mana   int
    Spells []Ability  // slice of interfaces!
}

func (m *Mage) Attack() int {
    // Try to cast the first affordable spell
    for _, spell := range m.Spells {
        if m.Mana >= spell.Cost() {
            m.Mana -= spell.Cost()
            return spell.Cost() * 4 // damage scales with cost
        }
    }
    return 3 // melee fallback — pathetic
}

func (m *Mage) AttackName() string {
    for _, spell := range m.Spells {
        if m.Mana >= spell.Cost() {
            return spell.Name()
        }
    }
    return "Weak Slap"
}

func (m *Mage) TakeDamage(amount int) {
    m.HP -= amount
    if m.HP < 0 { m.HP = 0 }
}

func (m *Mage) IsAlive() bool  { return m.HP > 0 }
func (m *Mage) GetName() string { return m.Name }
func (m *Mage) Status() string {
    return fmt.Sprintf("%s | HP: %d/%d | Mana: %d",
        m.Name, m.HP, m.MaxHP, m.Mana)
}
```

### 👺 Goblin (Enemy)

Same Fighter interface — the battle engine treats it identically to heroes.

```go
// goblin.go
package main

import "fmt"

type Goblin struct {
    Name string
    HP   int
    Rage int  // increases each turn
}

func (g *Goblin) Attack() int {
    g.Rage++
    return 8 + g.Rage  // gets stronger each turn
}
func (g *Goblin) AttackName() string   { return "Frenzied Claw" }
func (g *Goblin) TakeDamage(n int)     { g.HP -= n; if g.HP < 0 { g.HP = 0 } }
func (g *Goblin) IsAlive() bool         { return g.HP > 0 }
func (g *Goblin) GetName() string       { return g.Name }
func (g *Goblin) Status() string {
    return fmt.Sprintf("%s | HP: %d | Rage: %d", g.Name, g.HP, g.Rage)
}
```

---

## IV. Weapons & Abilities

> **The beauty here:** `Warrior.Weapon` is typed as `Weapon` (the interface). You can hot-swap a sword for an axe for a flail and the Warrior code never changes. That's the Dependency Inversion principle — naturally.

```go
// weapons.go
package main

// ── Greatsword ────────────────────────────────────────
type Greatsword struct{ Enchanted bool }

func (gs Greatsword) WeaponName() string {
    if gs.Enchanted { return "Enchanted Greatsword" }
    return "Greatsword"
}
func (gs Greatsword) Damage() int {
    if gs.Enchanted { return 22 }
    return 15
}
func (gs Greatsword) Special() string { return "Cleave" }

// ── Dagger ────────────────────────────────────────────
type Dagger struct{ Poisoned bool }

func (d Dagger) WeaponName() string {
    if d.Poisoned { return "Poisoned Dagger" }
    return "Dagger"
}
func (d Dagger) Damage() int    { return 9 }
func (d Dagger) Special() string {
    if d.Poisoned { return "Poison (3 dmg/turn)" }
    return "Quick Strike"
}

// ── Spells (implement Ability) ────────────────────────
type Fireball struct{}

func (f Fireball) Name() string { return "Fireball 🔥" }
func (f Fireball) Cost() int    { return 20 }
func (f Fireball) Execute(target Defender) string {
    target.TakeDamage(35)
    return "A blazing orb engulfs the target!"
}

type IceSpike struct{}

func (i IceSpike) Name() string { return "Ice Spike ❄" }
func (i IceSpike) Cost() int    { return 10 }
func (i IceSpike) Execute(target Defender) string {
    target.TakeDamage(18)
    return "Shards of ice pierce the enemy!"
}
```

> 🎯 Adding a new spell? Just create a struct and implement `Name()`, `Cost()`, `Execute()`. Zero changes to existing code. This is the **Open/Closed Principle** — open for extension, closed for modification.

---

## V. Battle Engine

### Type Switch — Special Behavior Per Type

The battle engine mostly treats everyone as a Fighter. But sometimes it needs to do something special based on the real type. That's what **type switches** are for.

```go
// battle.go
package main

import (
    "fmt"
    "math/rand"
)

// Logger interface — we'll mock this in tests
type Logger interface {
    Log(msg string)
    LogEvent(event string, data any)  // 'any' = empty interface!
}

type BattleEngine struct {
    Logger Logger  // injected dependency
}

// Fight runs a full battle between two fighters
func (b *BattleEngine) Fight(hero, enemy Fighter) Fighter {
    b.Logger.Log(fmt.Sprintf("⚔  %s vs %s", hero.GetName(), enemy.GetName()))

    turn := 0
    for hero.IsAlive() && enemy.IsAlive() {
        turn++
        b.Logger.Log(fmt.Sprintf("\n— Turn %d —", turn))

        // Hero attacks
        dmg := hero.Attack()
        b.applySpecials(hero, enemy)  // type switch happens here
        enemy.TakeDamage(dmg)
        b.Logger.Log(fmt.Sprintf("%s uses %s → %d dmg",
            hero.GetName(), hero.AttackName(), dmg))

        if !enemy.IsAlive() { break }

        // Enemy attacks
        dmg = enemy.Attack()
        hero.TakeDamage(dmg)
        b.Logger.Log(fmt.Sprintf("%s uses %s → %d dmg",
            enemy.GetName(), enemy.AttackName(), dmg))

        b.Logger.Log(hero.Status())
        b.Logger.Log(enemy.Status())
    }

    if hero.IsAlive() {
        b.Logger.Log("🏆 Hero wins!")
        return hero
    }
    b.Logger.Log("💀 Enemy wins!")
    return enemy
}

// applySpecials — type switch for per-type behavior
func (b *BattleEngine) applySpecials(attacker Fighter, target Fighter) {
    switch v := attacker.(type) {

    case *Mage:
        // Mages cast spells via the Ability interface
        for _, spell := range v.Spells {
            if v.Mana >= spell.Cost() {
                msg := spell.Execute(target)
                b.Logger.Log("  ✨ " + msg)
                break
            }
        }

    case *Rogue:
        // Rogues get a crit chance from stealth
        if v.Stealth && rand.Intn(3) == 0 {
            target.TakeDamage(15)
            v.Stealth = false
            b.Logger.Log("  🗡 Backstab! Extra 15 damage!")
        }

    case *Warrior:
        // Warriors occasionally cleave
        if rand.Intn(4) == 0 {
            b.Logger.Log("  🔥 Cleave! Armor shattered!")
        }

    default:
        // Unknown type — no special behavior
    }
}

// Tournament — fights a hero against many enemies
// Uses a slice of Fighters — pure polymorphism
func (b *BattleEngine) Tournament(hero Fighter, enemies []Fighter) {
    for _, enemy := range enemies {
        if !hero.IsAlive() { break }
        b.Fight(hero, enemy)
    }
}
```

> 💡 **Key insight:** `Fight` uses only the `Fighter` interface. `applySpecials` uses a type switch when it needs type-specific behavior. This separation keeps code clean — 95% works generically, 5% handles special cases.

---

## VI. Advanced Patterns

### 🌀 Pattern 1: Empty Interface (any)

`any` (alias for `interface{}`) accepts literally any value. Use sparingly — it loses type safety. But it's useful for things like logging, serialization, or generic containers.

```go
// logger.go
package main

import "fmt"

// ConsoleLogger — real implementation
type ConsoleLogger struct{ Verbose bool }

func (c *ConsoleLogger) Log(msg string) {
    fmt.Println(msg)
}

// LogEvent accepts 'any' — the empty interface
// Could be a string, int, struct, map — anything
func (c *ConsoleLogger) LogEvent(event string, data any) {
    if !c.Verbose { return }

    // Type switch to handle different data types
    switch v := data.(type) {
    case string:
        fmt.Printf("[EVENT] %s: %s\n", event, v)
    case int:
        fmt.Printf("[EVENT] %s: %d\n", event, v)
    case Fighter:
        fmt.Printf("[EVENT] %s: %s\n", event, v.Status())
    default:
        fmt.Printf("[EVENT] %s: %v\n", event, v)
    }
}
```

### 🔗 Pattern 2: Interface Wrapping (Decorator)

Wrap an interface with another struct that adds behavior. The wrapped object still satisfies the same interface.

```go
// buffed_fighter.go

// BuffedFighter wraps any Fighter and adds a damage multiplier
// It also satisfies Fighter itself — that's the decorator pattern
type BuffedFighter struct {
    Wrapped  Fighter  // holds any Fighter
    DmgBonus int
    BuffName string
}

func (b *BuffedFighter) Attack() int {
    return b.Wrapped.Attack() + b.DmgBonus  // augmented!
}
func (b *BuffedFighter) AttackName() string {
    return b.Wrapped.AttackName() + " ["+b.BuffName+"]"
}
// Delegate the rest to the wrapped Fighter
func (b *BuffedFighter) TakeDamage(n int) { b.Wrapped.TakeDamage(n) }
func (b *BuffedFighter) IsAlive() bool     { return b.Wrapped.IsAlive() }
func (b *BuffedFighter) GetName() string   { return b.Wrapped.GetName() }
func (b *BuffedFighter) Status() string    { return b.Wrapped.Status() }

// Usage:
// warrior := &Warrior{...}
// buffed  := &BuffedFighter{Wrapped: warrior, DmgBonus: 10, BuffName: "Berserk"}
// engine.Fight(buffed, goblin)  // works perfectly — BuffedFighter IS a Fighter
```

> 🎯 This is exactly how Go's standard library works. `io.LimitReader`, `bufio.Writer`, `gzip.Writer` all wrap other interfaces and add behavior. You just learned how they're built.

---

## VII. Mock Testing

### Why Interfaces Make Testing Easy

`BattleEngine` depends on a `Logger` interface — not a concrete `ConsoleLogger`. In tests, we inject a mock that captures logs instead of printing them. Zero real output, full behavior verification.

```go
// battle_test.go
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
    name        string
    hp          int
    attackDmg   int
    attackCalls int
}

func (m *MockFighter) Attack() int          { m.attackCalls++; return m.attackDmg }
func (m *MockFighter) AttackName() string   { return "Mock Strike" }
func (m *MockFighter) TakeDamage(n int)     { m.hp -= n }
func (m *MockFighter) IsAlive() bool        { return m.hp > 0 }
func (m *MockFighter) GetName() string      { return m.name }
func (m *MockFighter) Status() string       { return m.name }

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
```

> **Notice:** The tests never instantiate a real Warrior, Mage, or ConsoleLogger. `MockFighter` and `MockLogger` are completely independent. The `BattleEngine` works with both because they satisfy the same interfaces. *This is dependency injection.*

---

## VIII. Full main.go

```go
// main.go
package main

func main() {
    logger := &ConsoleLogger{Verbose: true}
    engine := &BattleEngine{Logger: logger}

    // ── Create heroes ────────────────────────────────
    warrior := &Warrior{
        Name:   "Thorin",
        HP:     120, MaxHP: 120,
        Armor:  5,
        Weapon: Greatsword{Enchanted: true},
    }

    mage := &Mage{
        Name:  "Zara",
        HP:    70, MaxHP: 70,
        Mana:  60,
        Spells: []Ability{Fireball{}, IceSpike{}},
    }

    // ── Wrap warrior with a buff ─────────────────────
    buffedWarrior := &BuffedFighter{
        Wrapped:  warrior,
        DmgBonus: 8,
        BuffName: "Blessed",
    }

    // ── Create enemies ───────────────────────────────
    enemies := []Fighter{  // slice of interface!
        &Goblin{Name: "Gruk",      HP: 50},
        &Goblin{Name: "Skrix",     HP: 80},
        &Goblin{Name: "Warchief",  HP: 130},
    }

    // ── Mage fights solo ─────────────────────────────
    engine.Fight(mage, &Goblin{Name: "Hobgoblin", HP: 60})

    // ── Buffed warrior runs a tournament ─────────────
    engine.Tournament(buffedWarrior, enemies)

    // ── Log the winner's status using LogEvent(any) ──
    logger.LogEvent("tournament_winner", buffedWarrior)
}
```

### Patterns Used in main.go

| Code                                 | Pattern               | Concept               |
| ------------------------------------ | --------------------- | --------------------- |
| `Spells: []Ability{...}`           | Slice of interface    | Polymorphism          |
| `BuffedFighter{Wrapped: warrior}`  | Interface wrapping    | Decorator pattern     |
| `[]Fighter{goblin1, goblin2, ...}` | Mixed types in slice  | Interface slice       |
| `engine.Fight(mage, ...)`          | Interface as argument | Polymorphic dispatch  |
| `logger.LogEvent("...", buffed)`   | any (empty interface) | Type-safe flexibility |

---

## ⚔ Your Next Challenges

| Challenge                               | What You'll Practice             |
| --------------------------------------- | -------------------------------- |
| Add a Paladin — heals self each turn   | New Fighter implementation       |
| Add a DragonBoss enemy with phases      | Complex interface implementation |
| Add a Poison DoT ability                | New Ability implementation       |
| Add a FileLogger that writes to disk    | Swapping Logger implementations  |
| Write tests for Warrior armor reduction | Mock fighters in unit tests      |
| Make BuffedFighter stack-able           | Recursive interface wrapping     |

---

*✦ ── THE REALM AWAITS ── ✦*
