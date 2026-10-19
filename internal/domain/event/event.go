package event

import (
	"encoding/json"
	"fmt"
	"time"
)

// DomainEvent 领域事件接口
type DomainEvent interface {
	EventID() string
	EventName() string
	OccurredAt() time.Time
	AggregateID() string
	String() string
}

// BaseEvent 基础事件
type BaseEvent struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	AggID      string    `json:"aggregate_id"`
	OccurredOn time.Time `json:"occurred_at"`
}

func (e BaseEvent) EventID() string       { return e.ID }
func (e BaseEvent) EventName() string     { return e.Name }
func (e BaseEvent) OccurredAt() time.Time { return e.OccurredOn }
func (e BaseEvent) AggregateID() string   { return e.AggID }
func (e BaseEvent) String() string {
	b, err := json.Marshal(e)
	if err != nil {
		return fmt.Sprintf("%s:%s", e.Name, e.AggID)
	}
	return string(b)
}

// EventPublisher 事件发布者接口
type EventPublisher interface {
	Publish(event DomainEvent) error
	PublishAll(events []DomainEvent) error
}

// EventHandler 事件处理器接口
type EventHandler interface {
	Handle(event DomainEvent) error
	CanHandle(eventName string) bool
}

// EventBus 事件总线接口
type EventBus interface {
	Subscribe(eventName string, handler EventHandler)
	Publish(event DomainEvent) error
}
