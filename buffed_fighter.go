package main

// BuffedFighter wraps any Fighter and adds a damage multiplier
// It also satisfies Fighter itself — that's the decorator pattern
type BuffedFighter struct {
    Wrapped    Fighter
    DmgBonus   int
    BuffName   string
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