package main

import "fmt"

type Mage struct {
    Name   string
    HP     int
    MaxHP  int
    Mana   int
    Spells []Ability
}

func (m *Mage) Attack() int {
    // Try to cast the first affordable spell
    for _, spell := range m.Spells {
        if m.Mana >= spell.Cost() {
            m.Mana -= spell.Cost()
            // we'll return damage, Execute handles effects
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