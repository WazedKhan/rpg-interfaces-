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
    Logger Logger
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

    // case *Rogue:
    //     // Rogues get a crit chance from stealth
    //     if v.Stealth && rand.Intn(3) == 0 {
    //         bonus := 15
    //         target.TakeDamage(bonus)
    //         v.Stealth = false
    //         b.Logger.Log("  🗡 Backstab! Extra 15 damage!")
    //     }

    case *Warrior:
        // Warriors occasionally cleave — also hits enemy armor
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
