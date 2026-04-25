package main

// ── Small, focused interfaces ──────────────────────────

// Attacker can deal damage
type Attacker interface {
    Attack() int      // returns damage dealt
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