package model

type Class struct {
	Auditorium      string `json:"auditorium"`
	BeginLesson     string `json:"beginLesson"`
	Date            string `json:"date"`
	DayOfWeekString string `json:"dayOfWeekString"`
	Discipline      string `json:"discipline"`
	EndLesson       string `json:"endLesson"`
	KindOfWork      string `json:"kindOfWork"`
	LecturerEmail   string `json:"lecturerEmail"`
	LecturerRank    string `json:"lecturer_rank"`
	LecturerName    string `json:"lecturer_title"`
}
