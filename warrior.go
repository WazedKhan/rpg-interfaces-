package main

import "fmt"

type Warrior struct {
    Name   string
    HP     int
    MaxHP  int
    Armor  int
    Weapon Weapon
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