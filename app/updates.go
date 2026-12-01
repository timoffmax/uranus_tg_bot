package app

import (
	"fmt"
	"github.com/timoffmax/vocabulary-bot/database"
	"github.com/timoffmax/vocabulary-bot/database/entity"
	"github.com/timoffmax/vocabulary-bot/model/api/request/message"
	"github.com/timoffmax/vocabulary-bot/model/api/request/payload"
	"github.com/timoffmax/vocabulary-bot/model/api/response"
	"github.com/timoffmax/vocabulary-bot/service/db"
	"github.com/timoffmax/vocabulary-bot/service/detection"
	"strconv"
	"time"
)

const watchingText = "I'm watching for ur anus"

const elapsedTextFormat = "%d days %d hours %d minutes %d seconds without anus mentioning"

// longPollTimeoutSeconds is how long Telegram holds getUpdates open; below request.HttpClientTimeout.
const longPollTimeoutSeconds = 25

// failedPollDelay is the pause after a failed getUpdates, so an outage doesn't spin.
const failedPollDelay = 5 * time.Second

func listenForUpdates() {
	var offset int

	for {
		lastProcessedUpd, err := processRecentUpdates(offset)

		if nil != lastProcessedUpd {
			offset = lastProcessedUpd.UpdateId + 1
		}

		if nil != err {
			time.Sleep(failedPollDelay)
		}
	}
}

// processRecentUpdates handles one getUpdates batch; the DB pool stays open between batches.
func processRecentUpdates(offset int) (*response.TgUpdate, error) {
	database.EstablishConnection()

	var lastProcessedUpd *response.TgUpdate
	updates, err := getRecentUpdates(offset)

	for _, update := range updates {
		processUpdate(update)
		lastProcessedUpd = update
	}

	return lastProcessedUpd, err
}

// getRecentUpdates long-polls Telegram and returns the updates and the getUpdates failure, if any.
func getRecentUpdates(offset int) ([]*response.TgUpdate, error) {
	updates := message.NewGetUpdates(payload.TgPlGetUpdates{
		Offset:         offset,
		Timeout:        longPollTimeoutSeconds,
		AllowedUpdates: []string{"message"},
	})

	respPayload := updates.ResponsePayload
	result := respPayload.Items

	return result, updates.Err
}

func processUpdate(upd *response.TgUpdate) {
	origMessage := upd.Message
	isUserMessage := (0 != origMessage.MessageId) && (0 != origMessage.From.Id)

	if (true == isUserMessage) && (true == detection.IsAnusMention(origMessage.Text)) {
		handleAnusMention(&origMessage)
	}
}

// handleAnusMention reports the time passed since the previous mention in the
// chat, acknowledges the new one, and records it.
func handleAnusMention(origMessage *response.TgMessage) {
	chatId := origMessage.Chat.Id
	storedChatId := strconv.FormatInt(chatId, 10)
	prevMessage := db.GetPreviousAnusMessage(storedChatId)

	if nil != prevMessage {
		elapsedText := formatElapsedTime(prevMessage.CreatedAt)
		sendReply(chatId, int(prevMessage.MessageId), elapsedText)
	}

	sendReply(chatId, origMessage.MessageId, watchingText)

	anusMessage := entity.AnusMessage{
		MessageId: uint(origMessage.MessageId),
		ChatId:    storedChatId,
	}

	db.CreateAnusMessage(&anusMessage)
}

// formatElapsedTime renders how much time has passed since the given moment.
func formatElapsedTime(since time.Time) string {
	elapsed := time.Since(since)
	totalSeconds := int64(elapsed.Seconds())

	if 0 > totalSeconds {
		totalSeconds = 0
	}

	result := fmt.Sprintf(
		elapsedTextFormat,
		totalSeconds/60/60/24,
		(totalSeconds/60/60)%24,
		(totalSeconds/60)%60,
		totalSeconds%60,
	)

	return result
}

// sendReply posts a text reply to the given message of the chat.
func sendReply(chatId int64, replyToMessageId int, text string) {
	requestPayload := payload.TgPlSendMessage{
		ChatId:    chatId,
		ParseMode: payload.ParseModeHTML,
	}
	requestPayload.Text = text
	requestPayload.ReplyToMessageId = replyToMessageId

	message.NewSendMessage(requestPayload)
}
