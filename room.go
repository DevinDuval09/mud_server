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

func (r *Room) ContainsCharacter(c string) bool {
	_, ok := r.Characters[c]
	return ok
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
	if len(skips) > 0 {
		for _, ptr := range skips {
			skip_map[ptr.Name] = ptr
		}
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

func (r *Room) GetDescription() string {
	var format = "%s\nThere are exits to the %s\n\nPeople: [%s]\nItems[%s]\n"
	var exits string
	for _, exit := range r.Exits {
		if exits == "" {
			exits = exit.Direction
		} else {
			exits += fmt.Sprintf(",%s", exit.Direction)
		}
	}

	var players string
	for _, p := range r.Characters {
		if players == "" {
			players = p.Name
		} else {
			players += fmt.Sprintf(",%s", p.Name)
		}
	}
	var items string

	for _, item := range r.Items {
		if items == "" {
			items = item.Description
		} else {
			items += fmt.Sprintf(",%s", item.Description)
		}
	}

	return fmt.Sprintf(format, r.Description, exits, players, items)
}
