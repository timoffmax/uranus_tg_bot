package entity

import (
	"gorm.io/gorm"
)

const ColumnChatId = "chat_id"

type AnusMessage struct {
	gorm.Model
	MessageId uint
	ChatId    string
}
