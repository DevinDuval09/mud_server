package mudserver

import (
	"fmt"
)

type World struct {
	Rooms   []Room
	Players []Character
}

func (w World) combat_round(attacker Character, target Character, room Room) {
	//Run a single combat round.

	//get AC
	var ac = target.getAC()

	//get attack roll
	var weapon = &attacker.Weapons[0]
	var attack_roll = attacker.attackRoll(weapon)

	//check for commands

	//if successful apply damage
	if attack_roll > ac {

	}

	//if target dies drop items into room
	if target.Hp <= 0 {
		w.addCorpse(&target, &room)
	}
}

func (w World) begin_combat(attacker Character, target Character, room Room) {
	//run combat until someone dies or someone flees

	//establish round order
	//execute round. If the taret is not attacking someone, they automatically retaliate

	//run combat round for everyone
}

func (w World) addCorpse(c *Character, r *Room) {

	corpse := Item{
		Description: fmt.Sprintf("Body of %s", &c.Name),
		isEquipment: false,
		Contents:    c.Inventory,
	}

	corpse.Contents = append(corpse.Contents, c.Equipment...)
	corpse.Contents = append(corpse.Contents, c.Weapons...)
}
