package service

import (
	"encoding/json"
	"errors"
	"faSchedule/model"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrGroupNotFound = errors.New("group not found")

type ScheduleService interface {
	GetGroup(groupName string) (model.Group, error)
	GetSchedules(groupId string, start time.Time, finish time.Time) ([]model.Class, error)
}

type scheduleService struct {
	apiUrl string
	client *http.Client
}

func NewScheduleService(apiUrl string) ScheduleService {
	return &scheduleService{
		apiUrl: apiUrl,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *scheduleService) GetGroup(groupName string) (model.Group, error) {
	query := url.Values{}
	query.Set("term", groupName)
	query.Set("type", "group")

	var groups []model.Group
	if err := s.getJSON("/search?"+query.Encode(), &groups); err != nil {
		return model.Group{}, fmt.Errorf("search group %q: %w", groupName, err)
	}
	if len(groups) == 0 {
		return model.Group{}, ErrGroupNotFound
	}

	// search returns partial matches too, so prefer the exact one if it's there
	for _, group := range groups {
		if strings.EqualFold(group.Label, groupName) {
			return group, nil
		}
	}
	return groups[0], nil
}

func (s *scheduleService) GetSchedules(groupId string, start time.Time, finish time.Time) ([]model.Class, error) {
	query := url.Values{}
	query.Set("start", start.Format("2006-01-02"))
	query.Set("finish", finish.Format("2006-01-02"))
	query.Set("lng", "1")

	var classes []model.Class
	path := "/schedule/group/" + url.PathEscape(groupId) + "?" + query.Encode()
	if err := s.getJSON(path, &classes); err != nil {
		return nil, fmt.Errorf("get schedule for group %s: %w", groupId, err)
	}
	return classes, nil
}

func (s *scheduleService) getJSON(path string, v any) error {
	response, err := s.client.Get(s.apiUrl + path)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", response.Status)
	}
	return json.NewDecoder(response.Body).Decode(v)
}
