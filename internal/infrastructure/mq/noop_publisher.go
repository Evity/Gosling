package mq

import (
	"context"
	"log"

	gameAgg "GList/internal/domain/aggregate/game"
)

// NoopEventPublisher 空操作事件发布者（用于开发/测试）
type NoopEventPublisher struct{}

// NewNoopEventPublisher 创建空操作事件发布者
func NewNoopEventPublisher() *NoopEventPublisher {
	return &NoopEventPublisher{}
}

// Publish 发布事件（记录日志但不实际发送）
func (p *NoopEventPublisher) Publish(ctx context.Context, events []gameAgg.DomainEvent) error {
	for _, event := range events {
		log.Printf("[EVENT] %s: %s (aggregate: %s)", 
			event.EventName(), 
			event.OccurredAt().Format("2006-01-02 15:04:05"),
			event.AggregateID())
	}
	return nil
}
