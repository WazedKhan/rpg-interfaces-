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
func (d Dagger) Damage() int   { return 9 }
func (d Dagger) Special() string {
    if d.Poisoned { return "Poison (3 dmg/turn)" }
    return "Quick Strike"
}

// ── Spells (implement Ability) ────────────────────────
type Fireball struct{}

func (f Fireball) Name() string { return "Fireball 🔥" }
func (f Fireball) Cost() int   { return 20 }
func (f Fireball) Execute(target Defender) string {
    dmg := 35
    target.TakeDamage(dmg)
    return "A blazing orb engulfs the target!"
}

type IceSpike struct{}

func (i IceSpike) Name() string { return "Ice Spike ❄" }
func (i IceSpike) Cost() int   { return 10 }
func (i IceSpike) Execute(target Defender) string {
    target.TakeDamage(18)
    return "Shards of ice pierce the enemy!"
}
