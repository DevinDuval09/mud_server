package main

import "fmt"

type RoomExit struct {
	Direction string
	Room      *Room
}
type Room struct {
	Description string
	Characters  map[string]*Character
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
	r.Characters[c.Name] = c
}

func (r *Room) RemoveCharacter(c *Character) {

	delete(r.Characters, c.Name)

}

func (r *Room) AddExit(direction string, room *Room) {
	r.Exits = append(r.Exits, &RoomExit{
		Direction: direction,
		Room:      room,
	})
}

func (r *Room) MakeAnnouncement(message string, skips ...*Character) {
	skip_map := make(map[string]*Character)
	for _, ptr := range skips {
		skip_map[ptr.Name] = ptr
	}
	for _, player := range r.Characters {
		_, ok := skip_map[player.Name]
		if ok {
			//Do nothing, player is in skip parameter
		} else {
			fmt.Printf("Adding %s to channel\n", message)
			player.IncomingMessage <- message
		}
	}
}
