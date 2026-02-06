package service

import (
	"encoding/json"
	"faSchedule/model"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type ScheduleService interface {
	GetGroup(groupName string) (model.Group, error)
	GetSchedules(groupId string, start string, finish string) ([]model.Class, error)
}

type scheduleService struct {
	apiUrl string
}

func NewScheduleService(apiUrl string) ScheduleService {
	return &scheduleService{apiUrl: apiUrl}
}

func (s *scheduleService) GetGroup(groupName string) (model.Group, error) {
	response, err := http.Get(s.apiUrl + "/search?term=" + groupName + "&type=group")
	if err != nil {
		fmt.Print(err.Error())
		os.Exit(1)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}

	var groups []model.Group
	err = json.Unmarshal(responseData, &groups)
	if err != nil {
		return model.Group{}, err
	}

	return groups[0], nil
}

func (s *scheduleService) GetSchedules(groupId string, start string, finish string) ([]model.Class, error) {
	response, err := http.Get(s.apiUrl + "/schedule/group/" + groupId + "?start=" + start + "&finish=" + finish + "&lng=1")
	if err != nil {
		fmt.Print(err.Error())
		os.Exit(1)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}

	var classes []model.Class
	err = json.Unmarshal(responseData, &classes)
	if err != nil {
		return nil, err
	}

	return classes, nil
}
