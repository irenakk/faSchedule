package handler

import (
	"context"
	"errors"
	"faSchedule/service"
	"fmt"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"log"
	"time"
)

const formatHint = "Напиши номер группы, дату начала и дату окончания через ;\n" +
	"Даты в формате ММ-ДД, например:\nПИ22-4в;11-03;11-08\n\n" +
	"Год подставится сам. Если нужен конкретный год, можно написать дату полностью: 2027-01-12."

type TelegramHandler struct {
	service service.ScheduleService
}

func NewTelegramHandler(service service.ScheduleService) *TelegramHandler {
	return &TelegramHandler{service: service}
}

func (h TelegramHandler) StartTelegramListener(ctx context.Context, bot *tgbotapi.BotAPI) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			log.Println("telegram listener stopped")
			return
		case update, ok := <-updates:
			if !ok {
				log.Println("updates channel closed")
				return
			}
			if update.Message == nil {
				continue
			}
			h.safeHandle(bot, update.Message)
		}
	}
}

// safeHandle makes sure that one bad message can't stop the whole bot.
func (h TelegramHandler) safeHandle(bot *tgbotapi.BotAPI, msg *tgbotapi.Message) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("panic while handling message %q: %v", msg.Text, r)
			h.send(bot, msg.Chat.ID, "Что-то пошло не так, попробуй ещё раз.")
		}
	}()
	h.handleMessage(bot, msg)
}

func (h TelegramHandler) handleMessage(bot *tgbotapi.BotAPI, msg *tgbotapi.Message) {
	chatID := msg.Chat.ID

	if msg.IsCommand() {
		switch msg.Command() {
		case "start":
			h.send(bot, chatID, "Привет! Я присылаю расписание групп Финансового университета.\n\n"+formatHint)
		case "help":
			h.send(bot, chatID, formatHint)
		default:
			h.send(bot, chatID, "Неизвестная команда")
		}
		return
	}

	req, err := parseRequest(msg.Text, time.Now().In(moscow))
	if err != nil {
		h.send(bot, chatID, err.Error()+"\n\n"+formatHint)
		return
	}

	group, err := h.service.GetGroup(req.Group)
	if errors.Is(err, service.ErrGroupNotFound) {
		h.send(bot, chatID, fmt.Sprintf("Группа «%s» не найдена. Проверь название, например ПИ22-4в.", req.Group))
		return
	}
	if err != nil {
		log.Println(err)
		h.send(bot, chatID, "Не получилось связаться с ruz.fa.ru, попробуй чуть позже.")
		return
	}

	schedules, err := h.service.GetSchedules(group.Id, req.Start, req.Finish)
	if err != nil {
		log.Println(err)
		h.send(bot, chatID, "Не получилось получить расписание с ruz.fa.ru, попробуй чуть позже.")
		return
	}

	if len(schedules) == 0 {
		h.send(bot, chatID, fmt.Sprintf("У группы %s нет занятий с %s по %s.",
			req.Group, req.Start.Format("02.01.2006"), req.Finish.Format("02.01.2006")))
		return
	}

	for _, schedule := range schedules {
		h.send(bot, chatID, schedule.Date+", "+schedule.DayOfWeekString+"\n"+schedule.BeginLesson+" - "+schedule.EndLesson+"\n"+schedule.Discipline+" ("+schedule.KindOfWork+") "+"\nАудитория: "+schedule.Auditorium+"\n"+schedule.LecturerRank+" "+schedule.LecturerName+" ("+schedule.LecturerEmail+") ")
	}
}

func (h TelegramHandler) send(bot *tgbotapi.BotAPI, chatID int64, text string) {
	if _, err := bot.Send(tgbotapi.NewMessage(chatID, text)); err != nil {
		log.Println("bot send error:", err)
	}
}
