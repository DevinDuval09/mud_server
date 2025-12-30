package main

import "fmt"

type Character struct {
	Name            string
	Description     string
	Str             int8
	Dex             int8
	Con             int8
	Cha             int8
	Int             int8
	Wis             int8
	Level           int8
	MaxHp           int16
	Hp              int16
	Exp             int32
	Skills          map[string]int8
	Inventory       []Item //stuff being held
	Equipment       []Item //stuff being worn
	Weapons         []Item //drawn weapons
	CommandQueue    []string
	Buffs           []Buff
	IncomingMessage chan string
}

func (c Character) getInventoryBuffs() map[string]int8 {
	buffs := make(map[string]int8)

	for _, i := range c.Inventory {
		for _, b := range i.Buffs {
			if !i.isEquipment {
				v, exists := buffs[b.Attribute]
				if exists {
					buffs[b.Attribute] += v
				} else {
					buffs[b.Attribute] = v
				}
			}
		}
	}

	return buffs

}

func (c Character) getEquipmentBuffs() map[string]int8 {
	buffs := make(map[string]int8)

	for _, i := range c.Equipment {
		for _, b := range i.Buffs {
			v, exists := buffs[b.Attribute]
			if exists {
				buffs[b.Attribute] += v
			} else {
				buffs[b.Attribute] = v
			}
		}
	}

	return buffs

}

func (c Character) getActiveBuffs() map[string]int8 {
	buffs := make(map[string]int8)

	for _, i := range c.Buffs {
		v, exists := buffs[i.Attribute]
		if exists {
			buffs[i.Attribute] += v
		} else {
			buffs[i.Attribute] = v
		}
	}

	return buffs
}

func (c Character) getBuffs() map[string]int8 {
	buffs := make(map[string]int8)
	var i_buffs = c.getInventoryBuffs()
	var e_buffs = c.getEquipmentBuffs()
	var a_buffs = c.getActiveBuffs()

	for attr, buff := range i_buffs {
		buffs[attr] = buff
	}

	for attr, buff := range e_buffs {
		_, exists := buffs[attr]
		if exists {
			buffs[attr] += buff
		} else {
			buffs[attr] = buff
		}
	}

	for attr, buff := range a_buffs {
		_, exists := buffs[attr]
		if exists {
			buffs[attr] += buff
		} else {
			buffs[attr] = buff
		}
	}

	return buffs
}

func (c Character) getAC() int8 {
	//get all the buffs
	var buffs = c.getBuffs() //buffs from inventory
	var dex = c.Dex + buffs["Dex"]
	//base AC is dex modifier
	return ((dex - 10) / 2) + buffs["Ac"]

}

func (c Character) attributeCheck(attr string) int8 {
	var buffs = c.getBuffs()

	switch attr {
	case "Str":
		return c.Str + buffs[attr]
	case "Dex":
		return c.Dex + buffs[attr]
	case "Con":
		return c.Con + buffs[attr]
	case "Cha":
		return c.Cha + buffs[attr]
	case "Int":
		return c.Cha + buffs[attr]
	case "Wis":
		return c.Wis + buffs[attr]
	default:
		return 0
	}
}

func (c Character) skillCheck(skill string) int8 {
	v, exists := c.Skills[skill]

	if exists {
		return v
	} else {
		return 0
	}
}

func (c Character) attackBonus(weapon *Item) int8 {
	if weapon != nil {
		var skill = c.skillCheck(weapon.Skill)
		var ability = c.attributeCheck(weapon.Attribute)
		return skill + ability
	} else {
		return c.skillCheck("Unarmed") + c.attributeCheck("Str")
	}
}

func (c Character) damageRoll(weapon *Item) int8 {
	var weapon_damage = roll_dice(weapon.DamageDiceType, weapon.DamageDiceQuantity)
	var character_damage = c.attributeCheck(weapon.Attribute)

	return weapon_damage + character_damage
}

func roll_stats() int8 {
	var total int8 = 0
	var drop = roll_dice(6, 1)

	var rolls = 0
	for rolls < 4 {
		var roll = roll_dice(6, 1)
		total += max(drop, roll)
		if roll < drop {
			drop = roll
		}
		rolls += 1
	}
	fmt.Println(fmt.Sprintf("Returning total %d", total))

	return total
}

func createCharacter(name string, descripion string) Character {
	character := Character{
		Name:            name,
		Description:     descripion,
		Str:             roll_stats(),
		Dex:             roll_stats(),
		Con:             roll_stats(),
		Cha:             roll_stats(),
		Int:             roll_stats(),
		Wis:             roll_stats(),
		Level:           1,
		Hp:              8,
		MaxHp:           8,
		Exp:             0,
		Inventory:       []Item{},
		Equipment:       []Item{},
		Skills:          map[string]int8{},
		Weapons:         []Item{},
		CommandQueue:    []string{},
		Buffs:           []Buff{},
		IncomingMessage: make(chan string),
	}
	var con_check = character.attributeCheck("Con")
	character.Hp += int16(con_check)
	character.MaxHp += int16(con_check)

	return character
}
