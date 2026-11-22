package memory

import (
	"time"

	"github.com/google/uuid"
)

// MessageMemory defines the memory for storing messages
type MessageMemory struct {
	Sender   string
	Content  string
	Time     time.Time
	GroupID  string
	MemoryID string
	// When shared is on, the message can be viewed by other groups
	Shared bool
}

// NewMessage creates new message memory
func NewMessage(
	sender string,
	content string,
	groupID string,
) *MessageMemory {
	id := uuid.NewString()
	return &MessageMemory{
		Sender:   sender,
		Content:  content,
		Time:     time.Now(),
		Shared:   false,
		GroupID:  groupID,
		MemoryID: id,
	}
}

// SwithcSharedState switches the shared state
func (msg *MessageMemory) SwitchSharedState() *MessageMemory {
	msg.Shared = !msg.Shared
	return msg
}
