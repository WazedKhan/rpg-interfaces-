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