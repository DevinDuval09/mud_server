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
