package main

// Ability is a special attack or spell
type Ability interface {
    Name() string
    Execute(target Defender) string  // returns flavor text
    Cost() int                          // mana/stamina cost
}

// Weapon interface
type Weapon interface {
    WeaponName() string
    Damage() int
    Special() string  // describes special effect
}