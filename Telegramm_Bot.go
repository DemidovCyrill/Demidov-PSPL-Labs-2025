package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

type DevilFruit struct {
	Number int    `json:"номер"`
	Name   string `json:"name"`
	Entity string `json:"entity"`
	Image  string `json:"image"`
	Type   string `json:"type"`
	Line   string `json:"line"`
}

type Response struct {
	Data []DevilFruit `json:"data"`
}

var Data Response

type Player struct {
	ID      int
	Name    string
	Role    string
	IsAlive bool
}

type MafiaGame struct {
	Players     []*Player
	GameStarted bool
}

type Bot struct {
	api          *tgbotapi.BotAPI
	mu           sync.RWMutex
	stats        map[int64]int
	shutdown     chan struct{}
	wg           sync.WaitGroup
	mode         string
	mafiaGames   map[int64]*MafiaGame
	waitingFor   map[int64]string
	savedPlayers map[int64][]string // Сохраненные имена игроков для повторного использования
}

func NewBot(token string) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	return &Bot{
		api:          api,
		stats:        make(map[int64]int),
		shutdown:     make(chan struct{}),
		mafiaGames:   make(map[int64]*MafiaGame),
		waitingFor:   make(map[int64]string),
		savedPlayers: make(map[int64][]string),
	}, nil
}

func (b *Bot) HandleUpdates() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates, err := b.api.GetUpdatesChan(u)
	if err != nil {
		log.Fatal(err)
	}

	updateChan := make(chan tgbotapi.Update, 100)

	for i := 0; i < 5; i++ {
		b.wg.Add(1)
		go b.worker(i, updateChan)
	}

	log.Println("Bot is starting... Press Ctrl+C to shutdown")

	for {
		select {
		case <-b.shutdown:
			log.Println("Shutdown signal received, stopping updates...")
			close(updateChan)
			return
		case update := <-updates:
			select {
			case updateChan <- update:
			case <-b.shutdown:
				close(updateChan)
				return
			default:
				log.Println("Update channel full, skipping update")
			}
		}
	}
}

func (b *Bot) worker(id int, updates <-chan tgbotapi.Update) {
	defer b.wg.Done()

	log.Printf("Worker %d started", id)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		log.Printf("Worker %d processing message from %s", id, update.Message.From.UserName)
		b.processMessage(update.Message)
	}

	log.Printf("Worker %d stopped", id)
}

func (b *Bot) processMessage(message *tgbotapi.Message) {
	select {
	case <-b.shutdown:
		log.Println("Skipping message processing - shutdown in progress")
		return
	default:
	}

	b.mu.Lock()
	b.stats[message.Chat.ID]++
	count := b.stats[message.Chat.ID]
	b.mu.Unlock()

	if message.IsCommand() {
		b.handleCommandMessage(message)
		return
	}

	if b.mode == "start" {
		response := fmt.Sprintf("Привет, %s! Выбери режим работы:\n/fruits - Режим работы с дьявольскими фруктами\n/mafia - режим для игры в мафию (помощь для ведущего)", message.From.FirstName)
		msg := tgbotapi.NewMessage(message.Chat.ID, response)
		b.api.Send(msg)
		return
	}

	if b.mode == "mafia" {
		b.handleMafiaInput(message)
		return
	}

	var response string

	switch {
	case b.mode == "fruits":
		switch {
		case strings.Contains(strings.ToLower(message.Text), "привет"):
			response = fmt.Sprintf("Привет, %s! 👋", message.From.FirstName)
		case strings.Contains(strings.ToLower(message.Text), "погода"):
			response = "Погода прекрасная! ☀️"
		default:
			response = fmt.Sprintf("Вы сказали: '%s'. Сообщение #%d в этом чате",
				message.Text, count)
		}
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, response)
	if _, err := b.api.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

func (b *Bot) handleMafiaInput(message *tgbotapi.Message) {
	chatID := message.Chat.ID
	text := strings.TrimSpace(message.Text)

	waitingFor, ok := b.waitingFor[chatID]
	if !ok || waitingFor == "" {
		msg := tgbotapi.NewMessage(chatID, "Используйте команды для управления игрой. /help для справки")
		b.api.Send(msg)
		return
	}

	switch waitingFor {
	case "players_count":
		count, err := strconv.Atoi(text)
		if err != nil || count < 4 {
			msg := tgbotapi.NewMessage(chatID, "Пожалуйста, введите число от 4 и больше")
			b.api.Send(msg)
			return
		}

		b.initNewGame(chatID, count)
		delete(b.waitingFor, chatID)
		b.askPlayerName(chatID, 1)

	case "player_name":
		parts := strings.Fields(text)
		if len(parts) < 2 {
			msg := tgbotapi.NewMessage(chatID, "Формат: [номер] [имя], например: 1 Вася")
			b.api.Send(msg)
			return
		}

		playerNum, err := strconv.Atoi(parts[0])
		if err != nil {
			msg := tgbotapi.NewMessage(chatID, "Неверный номер игрока")
			b.api.Send(msg)
			return
		}

		game := b.mafiaGames[chatID]
		if game == nil || playerNum < 1 || playerNum > len(game.Players) {
			msg := tgbotapi.NewMessage(chatID, "Неверный номер игрока")
			b.api.Send(msg)
			return
		}

		name := strings.Join(parts[1:], " ")
		game.Players[playerNum-1].Name = name

		if playerNum < len(game.Players) {
			b.askPlayerName(chatID, playerNum+1)
		} else {
			delete(b.waitingFor, chatID)
			b.askForRoles(chatID)
		}

	case "roles_assignment":
		b.assignRole(chatID, text)

	case "confirm_end":
		if strings.ToLower(text) == "да" || strings.ToLower(text) == "yes" {
			// Сохраняем имена игроков перед удалением игры
			game := b.mafiaGames[chatID]
			if game != nil {
				var playerNames []string
				for _, player := range game.Players {
					playerNames = append(playerNames, player.Name)
				}
				b.savedPlayers[chatID] = playerNames
			}

			delete(b.mafiaGames, chatID)
			delete(b.waitingFor, chatID)
			msg := tgbotapi.NewMessage(chatID, "Игра завершена. Хотите создать новую игру? Используйте /new")
			b.api.Send(msg)
		} else {
			delete(b.waitingFor, chatID)
			msg := tgbotapi.NewMessage(chatID, "Отмена завершения игры.")
			b.api.Send(msg)
		}

	default:
		delete(b.waitingFor, chatID)
		msg := tgbotapi.NewMessage(chatID, "Команда выполнена. Используйте /help для списка команд")
		b.api.Send(msg)
	}
}

func (b *Bot) askPlayerName(chatID int64, playerNum int) {
	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Введите имя игрока №%d (формат: %d Имя):", playerNum, playerNum))
	b.api.Send(msg)
	b.waitingFor[chatID] = "player_name"
}

func (b *Bot) initNewGame(chatID int64, playerCount int) {
	game := &MafiaGame{
		Players:     make([]*Player, playerCount),
		GameStarted: false,
	}

	for i := 0; i < playerCount; i++ {
		game.Players[i] = &Player{
			ID:      i + 1,
			Name:    fmt.Sprintf("Игрок %d", i+1),
			Role:    "",
			IsAlive: true,
		}
	}

	b.mafiaGames[chatID] = game

	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Создана новая игра на %d игроков!", playerCount))
	b.api.Send(msg)
}

func (b *Bot) askForRoles(chatID int64) {
	game := b.mafiaGames[chatID]
	if game == nil {
		return
	}

	var result strings.Builder
	result.WriteString("🎭 Введите роли для игроков в формате:\n[номер игрока] [роль]\n\n")
	result.WriteString("Примеры ролей:\n")
	result.WriteString("- мафия\n- доктор\n- шериф\n- любовница\n- дон\n- телохранитель\n- мирный\n\n")
	result.WriteString("Список игроков:\n")

	for _, player := range game.Players {
		result.WriteString(fmt.Sprintf("%d. %s\n", player.ID, player.Name))
	}

	msg := tgbotapi.NewMessage(chatID, result.String())
	b.api.Send(msg)

	b.waitingFor[chatID] = "roles_assignment"
}

func (b *Bot) assignRole(chatID int64, input string) {
	game := b.mafiaGames[chatID]
	if game == nil {
		return
	}

	parts := strings.Fields(input)
	if len(parts) < 2 {
		msg := tgbotapi.NewMessage(chatID, "Формат: [номер] [роль], например: 1 мафия")
		b.api.Send(msg)
		return
	}

	playerNum, err := strconv.Atoi(parts[0])
	if err != nil || playerNum < 1 || playerNum > len(game.Players) {
		msg := tgbotapi.NewMessage(chatID, "Неверный номер игрока")
		b.api.Send(msg)
		return
	}

	role := strings.ToLower(strings.Join(parts[1:], " "))

	// Проверяем корректность роли
	validRoles := map[string]string{
		"мафия":         "мафия",
		"доктор":        "доктор",
		"шериф":         "шериф",
		"любовница":     "любовница",
		"дон":           "дон",
		"телохранитель": "телохранитель",
		"мирный":        "мирный",
		"мирный житель": "мирный",
	}

	roleName, ok := validRoles[role]
	if !ok {
		msg := tgbotapi.NewMessage(chatID, "Неизвестная роль. Используйте: мафия, доктор, шериф, любовница, дон, телохранитель, мирный")
		b.api.Send(msg)
		return
	}

	game.Players[playerNum-1].Role = roleName
	game.GameStarted = true

	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Игроку %d (%s) назначена роль: %s",
		playerNum, game.Players[playerNum-1].Name, roleName))
	b.api.Send(msg)

	// Проверяем, все ли игроки получили роли
	allRolesAssigned := true
	for _, player := range game.Players {
		if player.Role == "" {
			allRolesAssigned = false
			break
		}
	}

	if allRolesAssigned {
		delete(b.waitingFor, chatID)
		msg := tgbotapi.NewMessage(chatID, "✅ Все роли назначены! Используйте /info чтобы увидеть полную информацию об игроках.")
		b.api.Send(msg)
	} else {
		msg := tgbotapi.NewMessage(chatID, "Введите следующую роль (номер роль):")
		b.api.Send(msg)
	}
}

func (b *Bot) handleCommandMessage(message *tgbotapi.Message) {
	command := message.Command()
	args := message.CommandArguments()

	switch b.mode {
	case "start":
		b.handleStartMode(message, command, args)
	case "fruits":
		b.handleFruitsMode(message, command, args)
	case "mafia":
		b.handleMafiaMode(message, command, args)
	}
}

func (b *Bot) handleStartMode(message *tgbotapi.Message, command string, args string) {
	switch command {
	case "start":
		msg := tgbotapi.NewMessage(message.Chat.ID,
			"Добро пожаловать! Я многопоточный бот на Go 🚀")
		b.api.Send(msg)

	case "help":
		msg := tgbotapi.NewMessage(message.Chat.ID, `Доступные команды:
/start - начало работы
/help - помощь
/fruits - перейти в режим фруктов
/mafia - перейти в режим помощи ведущего мафии`)
		b.api.Send(msg)

	case "stats":
		b.mu.RLock()
		count := b.stats[message.Chat.ID]
		b.mu.RUnlock()
		msg := tgbotapi.NewMessage(message.Chat.ID,
			fmt.Sprintf("В этом чате отправлено сообщений: %d", count))
		b.api.Send(msg)

	case "time":
		msg := tgbotapi.NewMessage(message.Chat.ID,
			fmt.Sprintf("Текущее время: %s", time.Now().Format("15:04:05")))
		b.api.Send(msg)

	case "echo":
		if args == "" {
			msg := tgbotapi.NewMessage(message.Chat.ID,
				"Напиши текст после команды /echo и я его повторю")
			b.api.Send(msg)
			return
		}
		msg := tgbotapi.NewMessage(message.Chat.ID, fmt.Sprintf("Эхо: %s", args))
		b.api.Send(msg)

	case "fruits":
		b.mode = "fruits"
		b.sendChangeMode(message.Chat.ID)

	case "mafia":
		b.mode = "mafia"
		b.sendChangeMode(message.Chat.ID)

	default:
		msg := tgbotapi.NewMessage(message.Chat.ID,
			"Неизвестная команда. Используйте /help для списка команд")
		b.api.Send(msg)
	}
}

func (b *Bot) handleFruitsMode(message *tgbotapi.Message, command string, args string) {
	switch command {
	case "start":
		msg := tgbotapi.NewMessage(message.Chat.ID,
			"Мы и так с вами уже работаем! Вы находитесь в разделе: Дьявольсие фрукты.")
		b.api.Send(msg)

	case "help":
		msg := tgbotapi.NewMessage(message.Chat.ID, `Доступные команды:
/start - начало работы
/help - помощь
/mafia - перейти в режим помощи ведущего мафии
/back - вернуться в начальный режим
/random - случайный фрукт`)
		b.api.Send(msg)

	case "random":
		b.sendRandomFruit(message.Chat.ID)

	case "back":
		b.mode = "start"
		b.sendChangeMode(message.Chat.ID)

	case "mafia":
		b.mode = "mafia"
		b.sendChangeMode(message.Chat.ID)

	default:
		msg := tgbotapi.NewMessage(message.Chat.ID,
			"Неизвестная команда. Используйте /help для списка команд")
		b.api.Send(msg)
	}
}

func (b *Bot) handleMafiaMode(message *tgbotapi.Message, command string, args string) {
	chatID := message.Chat.ID

	switch command {
	case "start":
		msg := tgbotapi.NewMessage(chatID,
			"Мы и так с вами уже работаем! Вы находитесь в разделе: Мафия.")
		b.api.Send(msg)

	case "help":
		msg := tgbotapi.NewMessage(chatID, `Доступные команды:
/new - создать новую игру
/info - информация об игроках (номера, имена, роли, статусы)
/kill [номер] - убить игрока
/alive [номер] - оживить игрока
/end - завершить игру
/back - вернуться в начальный режим
/fruits - перейти в режим дьявольских фруктов`)
		b.api.Send(msg)

	case "new":
		b.startNewGame(chatID)

	case "info":
		b.showGameInfo(chatID)

	case "kill":
		b.handleKillCommand(chatID, args)

	case "alive":
		b.handleAliveCommand(chatID, args)

	case "end":
		msg := tgbotapi.NewMessage(chatID, "Вы уверены, что хотите завершить игру? (да/нет)")
		b.api.Send(msg)
		b.waitingFor[chatID] = "confirm_end"

	case "back":
		b.mode = "start"
		b.sendChangeMode(chatID)

	case "fruits":
		b.mode = "fruits"
		b.sendChangeMode(chatID)

	default:
		msg := tgbotapi.NewMessage(chatID,
			"Неизвестная команда. Используйте /help для списка команд")
		b.api.Send(msg)
	}
}

func (b *Bot) startNewGame(chatID int64) {
	// Проверяем, есть ли сохраненные игроки
	if savedNames, ok := b.savedPlayers[chatID]; ok && len(savedNames) > 0 {
		msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Обнаружены сохраненные имена игроков (%d человек). Использовать их? (да/нет)", len(savedNames)))
		b.api.Send(msg)
		b.waitingFor[chatID] = "use_saved_players"
	} else {
		msg := tgbotapi.NewMessage(chatID, "Введите, сколько человек будет участвовать (от 4 и больше):")
		b.api.Send(msg)
		b.waitingFor[chatID] = "players_count"
	}
}

func (b *Bot) showGameInfo(chatID int64) {
	game := b.mafiaGames[chatID]
	if game == nil {
		msg := tgbotapi.NewMessage(chatID, "Нет активной игры. Создайте новую /new")
		b.api.Send(msg)
		return
	}

	var result strings.Builder
	result.WriteString("📋 Информация об игроках:\n\n")

	roleDisplay := map[string]string{
		"мафия":         "🔫 Мафия",
		"доктор":        "⚕️ Доктор",
		"шериф":         "👮 Шериф",
		"любовница":     "💋 Любовница",
		"дон":           "👑 Дон",
		"телохранитель": "🛡️ Телохранитель",
		"мирный":        "👤 Мирный",
	}

	for _, player := range game.Players {
		status := "✅ Жив"
		if !player.IsAlive {
			status = "💀 Мертв"
		}

		role := player.Role
		if role == "" {
			role = "❓ Не назначена"
		} else if displayRole, ok := roleDisplay[role]; ok {
			role = displayRole
		}

		result.WriteString(fmt.Sprintf("%d. %s\n   Роль: %s\n   Статус: %s\n\n",
			player.ID, player.Name, role, status))
	}

	// Добавляем статистику
	aliveCount := 0
	deadCount := 0
	for _, player := range game.Players {
		if player.IsAlive {
			aliveCount++
		} else {
			deadCount++
		}
	}

	result.WriteString(fmt.Sprintf("📊 Статистика:\n✅ Живых: %d\n💀 Мертвых: %d\nВсего: %d",
		aliveCount, deadCount, len(game.Players)))

	msg := tgbotapi.NewMessage(chatID, result.String())
	b.api.Send(msg)
}

func (b *Bot) handleKillCommand(chatID int64, args string) {
	game := b.mafiaGames[chatID]
	if game == nil {
		msg := tgbotapi.NewMessage(chatID, "Нет активной игры")
		b.api.Send(msg)
		return
	}

	if args == "" {
		msg := tgbotapi.NewMessage(chatID, "Используйте: /kill [номер игрока]")
		b.api.Send(msg)
		return
	}

	target, err := strconv.Atoi(args)
	if err != nil || target < 1 || target > len(game.Players) {
		msg := tgbotapi.NewMessage(chatID, "Неверный номер игрока")
		b.api.Send(msg)
		return
	}

	player := game.Players[target-1]
	if !player.IsAlive {
		msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Игрок %d (%s) уже мертв", target, player.Name))
		b.api.Send(msg)
		return
	}

	player.IsAlive = false
	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Игрок %d (%s) убит", target, player.Name))
	b.api.Send(msg)
}

func (b *Bot) handleAliveCommand(chatID int64, args string) {
	game := b.mafiaGames[chatID]
	if game == nil {
		msg := tgbotapi.NewMessage(chatID, "Нет активной игры")
		b.api.Send(msg)
		return
	}

	if args == "" {
		msg := tgbotapi.NewMessage(chatID, "Используйте: /alive [номер игрока]")
		b.api.Send(msg)
		return
	}

	target, err := strconv.Atoi(args)
	if err != nil || target < 1 || target > len(game.Players) {
		msg := tgbotapi.NewMessage(chatID, "Неверный номер игрока")
		b.api.Send(msg)
		return
	}

	player := game.Players[target-1]
	if player.IsAlive {
		msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Игрок %d (%s) уже жив", target, player.Name))
		b.api.Send(msg)
		return
	}

	player.IsAlive = true
	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Игрок %d (%s) оживлен", target, player.Name))
	b.api.Send(msg)
}

func (b *Bot) sendRandomFruit(chatID int64) {
	if len(Data.Data) == 0 {
		msg := tgbotapi.NewMessage(chatID, "Данные о фруктах не загружены")
		b.api.Send(msg)
		return
	}

	fruit := Data.Data[rand.Intn(len(Data.Data))]

	caption := fmt.Sprintf("🍎 %s\n📖 Тип: %s\n💬 %s",
		fruit.Name, fruit.Type, fruit.Line)

	if fruit.Image == "" {
		msg := tgbotapi.NewMessage(chatID, caption)
		b.api.Send(msg)
		return
	}

	photo := tgbotapi.NewPhotoShare(chatID, fruit.Image)
	photo.Caption = caption

	_, err := b.api.Send(photo)
	if err != nil {
		log.Printf("Error sending photo: %v", err)

		msg := tgbotapi.NewMessage(chatID,
			fmt.Sprintf("%s\n❌ Не удалось загрузить изображение", caption))
		b.api.Send(msg)
	}
}

func (b *Bot) sendChangeMode(chatID int64) {
	switch b.mode {
	case "start":
		msg := tgbotapi.NewMessage(chatID, `Вы вернулись в "начальный реежим"

Теперь вам доступны команды смены режимов:
/fruits - перейти в режим фруктов
/mafia - перейти в режим помощи ведущего мафии`)
		b.api.Send(msg)
		return
	case "fruits":
		msg := tgbotapi.NewMessage(chatID, `Вы перешли в режим Дьявольских фруктов!

Теперь вам доступны следующие команды:
/mafia - перейти в режим помощи ведущего мафии
/back - вернуться в начальный режим
/random - случайный фрукт`)
		b.api.Send(msg)
		return
	case "mafia":
		msg := tgbotapi.NewMessage(chatID, `Вы перешли в режим Помощи для ведущего игры мафия!

Теперь вам доступны следующие команды:
/new - создать новую игру
/info - информация об игроках
/kill [номер] - убить игрока
/alive [номер] - оживить игрока
/fruits - перейти в режим фруктов
/back - вернуться в начальный режим`)
		b.api.Send(msg)
		return
	}
}

func (b *Bot) Shutdown() {
	log.Println("Initiating graceful shutdown...")
	close(b.shutdown)
	b.wg.Wait()
	log.Println("All workers stopped")
}

func main() {
	token := "ради конфиденциальности вставлять свой токен не буду"
	if token == "" {
		log.Fatal("Set TELEGRAM_BOT_TOKEN environment variable")
	}

	rand.Seed(time.Now().UnixNano())

	db, err := os.ReadFile("One Piece.json")
	if err != nil {
		fmt.Println("ERROR reading file:", err)
		return
	}

	err = json.Unmarshal(db, &Data)
	if err != nil {
		fmt.Println("ERROR parsing JSON:", err)
		return
	}

	fmt.Printf("Загружено %d дьявольских фруктов\n\n", len(Data.Data))

	bot, err := NewBot(token)
	if err != nil {
		log.Fatal(err)
	}
	bot.mode = "start"
	log.Printf("Bot started: %s", bot.api.Self.UserName)

	done := make(chan struct{})
	go func() {
		defer close(done)
		bot.HandleUpdates()
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	log.Printf("Received signal: %v", sig)

	bot.Shutdown()
	<-done
	log.Println("Bot shutdown completed")
}
