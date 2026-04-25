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
        BuffName:  "Blessed",
    }

    // ── Create enemies ───────────────────────────────
    enemies := []Fighter{  // slice of interface!
        &Goblin{Name: "Gruk",   HP: 50},
        &Goblin{Name: "Skrix",  HP: 80},
        &Goblin{Name: "Warchief", HP: 130},
    }

    // ── Mage fights solo ─────────────────────────────
    engine.Fight(mage, &Goblin{Name: "Hobgoblin", HP: 60})

    // ── Buffed warrior runs a tournament ─────────────
    engine.Tournament(buffedWarrior, enemies)

    // ── Log the winner's status using LogEvent(any) ──
    logger.LogEvent("tournament_winner", buffedWarrior)
}