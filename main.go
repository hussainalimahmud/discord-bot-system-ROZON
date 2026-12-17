package main

import (
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	_ "time/tzdata"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"

	"rozon-go-bot/internal/commands"
	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/database"
	"rozon-go-bot/internal/events"
	"rozon-go-bot/internal/repositories"
	"rozon-go-bot/internal/services"
)

func main() {
	_ = godotenv.Load()

	token := strings.TrimSpace(os.Getenv("DISCORD_TOKEN"))
	if token == "" {
		log.Println("Token tidak ditemukan! Pastikan file .env sudah benar.")
		return
	}

	db, err := database.Open(filepath.Join(".", config.DatabaseFileName))
	if err != nil {
		log.Fatalf("gagal inisialisasi database: %v", err)
	}
	defer db.Close()

	session, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("gagal membuat session discord: %v", err)
	}

	session.Identify.Intents = discordgo.IntentsGuilds |
		discordgo.IntentsGuildMessages |
		discordgo.IntentsGuildMembers |
		discordgo.IntentsGuildVoiceStates |
		discordgo.IntentsMessageContent

	userRepo := repositories.NewUserRepository(db)
	reminderRepo := repositories.NewReminderRepository(db)
	prisonerRepo := repositories.NewPrisonerRepository(db)
	ticketRepo := repositories.NewTicketRepository(db)
	updateRepo := repositories.NewUpdateRepository(db)
	vipRepo := repositories.NewVIPRepository(db)
	tickets, err := services.NewTicketService(ticketRepo)
	if err != nil {
		log.Fatalf("gagal memuat aktivitas tiket: %v", err)
	}

	cmdCtx := &commands.Context{
		Points:       services.NewPointService(userRepo),
		Roles:        services.NewRoleService(),
		Reminders:    services.NewReminderService(reminderRepo),
		Tickets:      tickets,
		AntiSpam:     services.NewAntiSpamService(),
		Guard:        services.NewGuardService(),
		PrisonerRepo: prisonerRepo,
		UpdateRepo:   updateRepo,
		VIPRepo:      vipRepo,
	}

	handler := events.NewHandler(session, cmdCtx, services.NewTextFilterService())
	handler.Register()
	handler.StartBackgroundTasks()

	session.State.MaxMessageCount = 10

	if err := session.Open(); err != nil {
		log.Fatalf("gagal membuka koneksi discord: %v", err)
	}
	defer session.Close()

	log.Println("Bot berjalan. Tekan Ctrl+C untuk menonaktifkan bot.")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-stop

	log.Println("Menutup bot...")
}
