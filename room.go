package mudserver

type RoomExit struct {
	Direction string
	Room      Room
}
type Room struct {
	Characters []Character
	Items      []Item
	Exits      []RoomExit
}

func (r Room) ContainsCharacter(c *Character) bool {
	for _, character := range r.Characters {
		if character.Name == c.Name {
			return true
		}
	}

	return false
}
