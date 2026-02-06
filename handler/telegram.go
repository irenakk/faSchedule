package handler

import (
	"context"
	"faSchedule/service"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"log"
	"strings"
)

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

			chatID := update.Message.Chat.ID

			if update.Message.IsCommand() {
				switch update.Message.Command() {
				case "start":
					msg := tgbotapi.NewMessage(chatID, "Привет! Чтобы получить расписание группы, напиши её номер, дату начала и окончания периода в формате ММ-ДД через ;.")
					if _, err := bot.Send(msg); err != nil {
						log.Println("bot send error:", err)
					}
				case "help":
					msg := tgbotapi.NewMessage(chatID, "Чтобы получить расписание группы, напиши её номер, дату начала и окончания периода в формате ММ-ДД через ;.")
					if _, err := bot.Send(msg); err != nil {
						log.Println("bot send error:", err)
					}
				default:
					msg := tgbotapi.NewMessage(chatID, "Неизвестная команда")
					bot.Send(msg)
				}
				continue
			}

			texts := strings.Split(update.Message.Text, ";")
			group, err := h.service.GetGroup(texts[0])
			if err != nil {
				log.Println(err)
			}
			schedules, err := h.service.GetSchedules(group.Id, "2026-"+texts[1], "2026-"+texts[2])
			if err != nil {
				log.Println(err)
			}
			for _, schedule := range schedules {
				bot.Send(tgbotapi.NewMessage(chatID, schedule.Date+", "+schedule.DayOfWeekString+"\n"+schedule.BeginLesson+" - "+schedule.EndLesson+"\n"+schedule.Discipline+" ("+schedule.KindOfWork+") "+"\nАудитория: "+schedule.Auditorium+"\n"+schedule.LecturerRank+" "+schedule.LecturerName+" ("+schedule.LecturerEmail+") "))
			}
		}
	}
}
