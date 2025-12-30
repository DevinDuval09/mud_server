package main

import "fmt"

type RoomExit struct {
	Direction string
	Room      *Room
}
type Room struct {
	Description string
	Characters  []*Character
	Items       []Item
	Exits       []*RoomExit //TODO: make this into a map of direction:room ptr
}

func (r *Room) ContainsCharacter(c *Character) bool {
	for _, character := range r.Characters {
		if character.Name == c.Name {
			return true
		}
	}

	return false
}

func (r *Room) AddCharacter(c *Character) {
	r.Characters = append(r.Characters, c)
}

func (r *Room) RemoveCharacter(c *Character) *Character {

	//get index
	var index int
	var character *Character
	for i, player := range r.Characters {
		if player.Name == c.Name {
			index = i
			character = player
			break
		}
	}

	r.Characters[index] = r.Characters[len(r.Characters)-1]
	r.Characters = r.Characters[:len(r.Characters)-1]

	return character

}

func (r *Room) AddExit(direction string, room *Room) {
	r.Exits = append(r.Exits, &RoomExit{
		Direction: direction,
		Room:      room,
	})
}

func (r *Room) MakeAnnouncement(message string, skip_player *Character) {
	for _, c := range r.Characters {
		if skip_player.Name != c.Name {
			fmt.Printf("Adding %s to channel\n", message)
			c.IncomingMessage <- message
		}
	}
}
