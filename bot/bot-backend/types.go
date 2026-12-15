package botbackend

type boqSection struct {
	Name  string             `json:"section_name"`
	Rooms map[string]boqRoom `json:"room"`
}

type boqRoom struct {
	Name  string             `json:"room_name"`
	Tasks map[string]boqTask `json:"task"`
}

type boqTask struct {
	Name   string `json:"task_name"`
	Status string `json:"status"`
}
