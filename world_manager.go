package main

import (
	"fmt"
	"time"
)

type World struct {
	//manage game state; ie: keep track of players, inventory, equipment, run combat, move players around, and
	//announce to everyone what's happening as appropriate
	//TODO: make Players into map, player name is key
	Rooms     []*Room
	Players   []Character
	Locations map[string]*Room //character name: current location
	Name      string
}

func (w *World) combat_round(attacker *Character, target *Character, room *Room) {
	//Run a single combat round.
	fmt.Printf("Running combat round: %s attacking %s\n", attacker.Name, target.Name)
	//get AC
	var ac = target.getAC()
	fmt.Println("Got AC")
	//get attack roll
	var weapon = &Item{}
	if len(attacker.Weapons) > 0 {
		weapon = &attacker.Weapons[0]
	}
	var attack_bonus = attacker.attackBonus(weapon)
	//check for commands

	//if successful apply damage
	var attack_roll = roll_dice(20, 1)
	var attack_value = attack_roll + attack_bonus
	var damage int8 = 0
	if (attack_value > ac || attack_roll == 20) && attack_roll != 1 {
		var format = "%s hit %s for %d damage."
		damage = attacker.damageRoll(weapon)
		if attack_roll == 20 {
			fmt.Println("CRITICAL HIT")
			format = "%s landed a critical hit on %s for %d damage!"
			var crit = max(attacker.attributeCheck("Str"), 1)
			if weapon != nil {
				crit = (int8(weapon.DamageDiceType) * int8(weapon.DamageDiceQuantity))
			}
			damage += crit
			fmt.Printf("combat_round damage: %d\n", damage)
		}
		fmt.Printf("%s hit for %d\n", attacker.Name, damage)
		var message = fmt.Sprintf(format, attacker.Name, target.Name, damage)

		target.Hp -= int16(damage)
		attacker.IncomingMessage <- message
		target.IncomingMessage <- message
	} else {
		fmt.Println("MISSED")
		var message = fmt.Sprintf("%s managed to evade the attack of %s!", target.Name, attacker.Name)

		attacker.IncomingMessage <- message
		target.IncomingMessage <- message
	}

	//if target dies drop items into room
	if target.Hp <= 0 {
		fmt.Printf("%s DIED\n", target.Name)
		var message = fmt.Sprintf("%s has killed %s.", attacker.Name, target.Name)
		attacker.IncomingMessage <- message
		target.IncomingMessage <- message
		w.addCorpse(target, room)
		room.MakeAnnouncement(message, attacker, target)
	}
}

func (w *World) begin_combat(attacker *Character, target *Character, room *Room) {
	//run combat until someone dies or someone flees
	room.MakeAnnouncement(fmt.Sprintf("%s attacked %s!", attacker.Name, target.Name))
	for attacker.Hp > 0 && target.Hp > 0 && room.ContainsCharacter(attacker.Name) && room.ContainsCharacter(target.Name) {
		//establish round order
		var order [2]*Character
		if (attacker.attributeCheck("Dex") + roll_dice(20, 1)) > (target.attributeCheck("Dex") + roll_dice(20, 1)) {
			order[0] = attacker
			order[1] = target
		} else {
			order[0] = target
			order[1] = attacker
		}
		//run combat round for everyone
		//execute round. If the taret is not attacking someone, they automatically retaliate
		w.combat_round(order[0], order[1], room)
		if order[1].Hp < 0 {
			break
		}
		w.combat_round(order[1], order[0], room)
		if order[0].Hp < 0 {
			break
		}
		room.MakeAnnouncement(fmt.Sprintf("%s and %s are fighting.", attacker.Name, target.Name), attacker, target)
		time.Sleep(1 * time.Second)
	}
}

func (w *World) addCorpse(c *Character, r *Room) {
	//remove character
	r.RemoveCharacter(c)
	//make corpse and add it to the items in the room
	corpse := Item{
		Description: fmt.Sprintf("Body of %s", c.Name),
		isEquipment: false,
		Contents:    c.Inventory,
	}

	corpse.Contents = append(corpse.Contents, c.Equipment...)
	corpse.Contents = append(corpse.Contents, c.Weapons...)
	r.Items = append(r.Items, corpse)
}

func (w *World) moveCharacter(c *Character, oldroom *Room, direction string) string {
	fmt.Printf("Moving character %s\n", direction)
	var newroom *Room = nil
	for _, exit := range oldroom.Exits {
		if exit.Direction == direction {
			newroom = exit.Room
			break
		}
	}
	if newroom != nil {
		oldroom.RemoveCharacter(c)
		newroom.AddCharacter(c)
		w.Locations[c.Name] = newroom
		oldroom.MakeAnnouncement(fmt.Sprintf("%s left %s.", c.Name, direction), c)
		newroom.MakeAnnouncement(fmt.Sprintf("%s has entered the room.", c.Name), c)
		return newroom.GetDescription()
	} else {
		return fmt.Sprintf("You can't seem to find a way to get %s", direction)
	}
}

func (w *World) MakeCharacter(name string, startingRoom *Room) string {
	w.Players = append(w.Players, createCharacter(name, "A man of medium build.")) //character not getting appended
	var p = w.getPlayer(name)
	startingRoom.AddCharacter(p)
	w.Locations[p.Name] = startingRoom
	return startingRoom.Description
}

func (w *World) getPlayer(name string) *Character {
	for _, character := range w.Players {
		if character.Name == name {
			return &character
		}
	}
	return nil
}

func (w *World) RunBot(bot *Character) {

}

func createTestWorld(name string) *World {
	var room1 = Room{
		Description: "A grass field with heavy, impassible bushes in all directions except to the north.",
		Characters:  make(map[string]*Character),
		Items:       make([]Item, 0),
		Exits:       make([]*RoomExit, 0),
	}

	var room2 = Room{
		Description: "A grass field with heavy, impassible bushes to the east and west.\nThe field goes south, while there is a wooden shack to the north.",
		Characters:  make(map[string]*Character),
		Items:       make([]Item, 0),
		Exits:       make([]*RoomExit, 0),
	}

	var room3 = Room{
		Description: "A plain wooden shack. To the south you can see a grassy field.",
		Characters:  make(map[string]*Character),
		Items:       make([]Item, 0),
		Exits:       make([]*RoomExit, 0),
	}
	room1.AddExit("north", &room2)
	room2.AddExit("south", &room1)
	room2.AddExit("north", &room3)
	room3.AddExit("south", &room2)

	return &World{
		Players:   make([]Character, 0),
		Rooms:     []*Room{&room1, &room2, &room3},
		Locations: make(map[string]*Room),
		Name:      name,
	}
}

func FormatResponse(message string) {

}
