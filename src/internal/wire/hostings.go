package wire

type Hostings struct {
	Version int       `json:"version"`
	Rooms   []Hosting `json:"rooms"`
}

type Hosting struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	People   int    `json:"people"`
	Capacity int    `json:"capacity"`
	Locked   bool   `json:"locked"`
	Protocol int    `json:"protocol"`
}
