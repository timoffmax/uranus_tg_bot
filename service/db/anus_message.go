package db

import (
	"errors"
	"github.com/timoffmax/vocabulary-bot/database"
	"github.com/timoffmax/vocabulary-bot/database/entity"
	"gorm.io/gorm"
)

// GetPreviousAnusMessage returns the last recorded anus message of the chat,
// or nil when the chat has none yet.
func GetPreviousAnusMessage(chatId string) *entity.AnusMessage {
	var result *entity.AnusMessage

	anusMessage := &entity.AnusMessage{}
	conn := database.DbConnection
	queryResult := conn.Where(entity.ColumnChatId+" = ?", chatId).Last(anusMessage)
	notFound := errors.Is(queryResult.Error, gorm.ErrRecordNotFound)

	if (nil == queryResult.Error) && (false == notFound) {
		result = anusMessage
	}

	return result
}

// CreateAnusMessage stores a newly detected anus message.
func CreateAnusMessage(anusMessage *entity.AnusMessage) error {
	var err error

	conn := database.DbConnection
	queryResult := conn.Create(anusMessage)

	if nil != queryResult.Error {
		err = queryResult.Error
	}

	return err
}
