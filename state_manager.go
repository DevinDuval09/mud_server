package mudserver

type World struct {
	Rooms   []Room
	Players []Character
}

func combat_round(w World, attacker Character, target Character, room Room) {
	//Run a single combat round.

	//check for commands

	//Get AC
	//roll for attack
	//if successful apply damage
	//if target dies drop items into room
}

func begin_combat(w World, attacker Character, target Character, room Room) {
	//run combat until someone dies or someone flees

	//establish round order
	//execute round. If the taret is not attacking someone, they automatically retaliate

	//run combat round for everyone
}
