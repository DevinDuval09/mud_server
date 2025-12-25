package mudserver

type Buff struct {
	Attribute string
	Value     int8
}
type Item struct {
	Description string
	Skill       string
	isEquipment bool
	Buffs       []Buff
	Contents    []Item
	Weapon
}

type Weapon struct {
	Attribute          string
	DamageDiceType     int
	DamageDiceQuantity int
	DamageType         string
}
