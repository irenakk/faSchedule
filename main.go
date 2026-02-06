package main

import (
	"context"
	"faSchedule/config"
	"faSchedule/handler"
	"faSchedule/service"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.Load("config.env")
	if err != nil {
		log.Printf("Warning: failed to load config.env: %v, using environment variables", err)
		cfg, err = config.Load("")
		if err != nil {
			log.Fatalf("Failed to load configuration: %v", err)
		}
	}

	// create bot
	bot, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		log.Fatalf("failed to create bot: %v", err)
	}
	bot.Debug = false
	log.Printf("Authorized on account %s", bot.Self.UserName)

	// graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	apiUrl := "https://ruz.fa.ru/api"

	scheduleService := service.NewScheduleService(apiUrl)
	telegramHandler := handler.NewTelegramHandler(scheduleService)
	go telegramHandler.StartTelegramListener(ctx, bot)

	// wait for signal
	<-sigs
	log.Println("shutting down notifier...")
	cancel()
	time.Sleep(500 * time.Millisecond)
}
