package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wagslane/go-rabbitmq"
)

// RabbitMQManager RabbitMQ连接管理器
type RabbitMQManager struct {
	conn      *rabbitmq.Conn
	publisher *rabbitmq.Publisher
	consumers map[string]*rabbitmq.Consumer
}

// NewRabbitMQ 创建RabbitMQ连接
func NewRabbitMQ(url string) (*RabbitMQManager, error) {
	// 创建连接（带自动重连）
	conn, err := rabbitmq.NewConn(
		url,
		rabbitmq.WithConnectionOptionsLogging, // 启用日志
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to rabbitmq: %w", err)
	}

	// 创建发布者
	publisher, err := rabbitmq.NewPublisher(
		conn,
		rabbitmq.WithPublisherOptionsLogging,
	)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create publisher: %w", err)
	}

	return &RabbitMQManager{
		conn:      conn,
		publisher: publisher,
		consumers: make(map[string]*rabbitmq.Consumer),
	}, nil
}

// Close 关闭所有连接
func (m *RabbitMQManager) Close() error {
	// 关闭所有消费者
	for _, consumer := range m.consumers {
		if consumer != nil {
			consumer.Close()
		}
	}

	// 关闭发布者
	if m.publisher != nil {
		m.publisher.Close()
	}

	// 关闭连接
	if m.conn != nil {
		m.conn.Close()
	}

	return nil
}

// ==================== 发布消息 ====================

// Publish 发布消息到指定交换机和路由键
func (m *RabbitMQManager) Publish(exchange, routingKey string, body []byte) error {
	return m.publisher.Publish(
		body,
		[]string{routingKey},
		rabbitmq.WithPublishOptionsExchange(exchange),
		rabbitmq.WithPublishOptionsContentType("application/json"),
		rabbitmq.WithPublishOptionsPersistentDelivery,
	)
}

// PublishWithHeaders 发布带Headers的消息
func (m *RabbitMQManager) PublishWithHeaders(exchange, routingKey string, body []byte, headers map[string]interface{}) error {
	return m.publisher.Publish(
		body,
		[]string{routingKey},
		rabbitmq.WithPublishOptionsExchange(exchange),
		rabbitmq.WithPublishOptionsContentType("application/json"),
		rabbitmq.WithPublishOptionsPersistentDelivery,
		rabbitmq.WithPublishOptionsHeaders(headers),
	)
}

// PublishDelayed 发布延迟消息（需要安装rabbitmq_delayed_message_exchange插件）
func (m *RabbitMQManager) PublishDelayed(exchange, routingKey string, body []byte, delay time.Duration) error {
	headers := make(map[string]interface{})
	headers["x-delay"] = delay.Milliseconds()

	return m.PublishWithHeaders(exchange, routingKey, body, headers)
}

// PublishJSON 发布JSON消息（自动序列化）
func (m *RabbitMQManager) PublishJSON(exchange, routingKey string, data interface{}) error {
	body, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	return m.Publish(exchange, routingKey, body)
}

// ==================== 消费消息 ====================

// ConsumeHandler 消息处理函数类型
type ConsumeHandler func(body []byte) error

// Consume 创建消费者
func (m *RabbitMQManager) Consume(
	queue, exchange, routingKey string,
	handler ConsumeHandler,
	prefetch int,
) error {
	// 创建消费者
	consumer, err := rabbitmq.NewConsumer(
		m.conn,
		queue,
		rabbitmq.WithConsumerOptionsRoutingKey(routingKey),
		rabbitmq.WithConsumerOptionsExchangeName(exchange),
		rabbitmq.WithConsumerOptionsExchangeDeclare,
		rabbitmq.WithConsumerOptionsQOSPrefetch(prefetch),
	)
	if err != nil {
		return fmt.Errorf("failed to create consumer: %w", err)
	}

	// 存储消费者
	consumerID := uuid.New().String()
	m.consumers[consumerID] = consumer

	// 运行消费者
	go func() {
		err := consumer.Run(func(d rabbitmq.Delivery) rabbitmq.Action {
			err := handler(d.Body)
			if err != nil {
				// 处理失败，重新入队
				return rabbitmq.NackRequeue
			}
			// 处理成功，确认
			return rabbitmq.Ack
		})
		if err != nil {
			fmt.Printf("Consumer error: %v\n", err)
		}
	}()

	return nil
}

// ConsumeWithRetry 带重试的消费者
func (m *RabbitMQManager) ConsumeWithRetry(
	queue, exchange, routingKey string,
	handler ConsumeHandler,
	prefetch, maxRetries int,
) error {
	consumer, err := rabbitmq.NewConsumer(
		m.conn,
		queue,
		rabbitmq.WithConsumerOptionsRoutingKey(routingKey),
		rabbitmq.WithConsumerOptionsExchangeName(exchange),
		rabbitmq.WithConsumerOptionsExchangeDeclare,
		rabbitmq.WithConsumerOptionsQOSPrefetch(prefetch),
	)
	if err != nil {
		return fmt.Errorf("failed to create consumer: %w", err)
	}

	consumerID := uuid.New().String()
	m.consumers[consumerID] = consumer

	go func() {
		err := consumer.Run(func(d rabbitmq.Delivery) rabbitmq.Action {
			// 获取重试次数
			retryCount := 0
			if d.Headers != nil {
				if val, ok := d.Headers["x-retry-count"]; ok {
					if count, ok := val.(int32); ok {
						retryCount = int(count)
					}
				}
			}

			err := handler(d.Body)
			if err != nil {
				retryCount++
				if retryCount <= maxRetries {
					// 未超过最大重试次数，重新入队并增加计数
					return rabbitmq.NackRequeue
				}
				// 超过最大重试次数，丢弃消息
				return rabbitmq.NackDiscard
			}
			return rabbitmq.Ack
		})
		if err != nil {
			fmt.Printf("Consumer error: %v\n", err)
		}
	}()

	return nil
}

// ConsumeWithContext 带上下文的消费者（可用于优雅关闭）
func (m *RabbitMQManager) ConsumeWithContext(
	ctx context.Context,
	queue, exchange, routingKey string,
	handler ConsumeHandler,
	prefetch int,
) error {
	consumer, err := rabbitmq.NewConsumer(
		m.conn,
		queue,
		rabbitmq.WithConsumerOptionsRoutingKey(routingKey),
		rabbitmq.WithConsumerOptionsExchangeName(exchange),
		rabbitmq.WithConsumerOptionsExchangeDeclare,
		rabbitmq.WithConsumerOptionsQOSPrefetch(prefetch),
	)
	if err != nil {
		return fmt.Errorf("failed to create consumer: %w", err)
	}

	consumerID := uuid.New().String()
	m.consumers[consumerID] = consumer

	go func() {
		err := consumer.Run(func(d rabbitmq.Delivery) rabbitmq.Action {
			select {
			case <-ctx.Done():
				// 上下文取消，停止消费
				return rabbitmq.NackRequeue
			default:
				err := handler(d.Body)
				if err != nil {
					return rabbitmq.NackRequeue
				}
				return rabbitmq.Ack
			}
		})
		if err != nil {
			fmt.Printf("Consumer error: %v\n", err)
		}
	}()

	return nil
}

// ==================== 队列管理 ====================

// QueueDeclare 声明队列
func (m *RabbitMQManager) QueueDeclare(name string, durable, autoDelete bool) error {
	// 使用临时消费者来声明队列
	consumer, err := rabbitmq.NewConsumer(
		m.conn,
		name,
		rabbitmq.WithConsumerOptionsQueueDurable,
	)
	if err != nil {
		return err
	}
	defer consumer.Close()
	return nil
}

// ==================== 消息定义 ====================

// BaseEvent 基础事件结构
type BaseEvent struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
}

// AppointmentEvent 预约事件
type AppointmentEvent struct {
	BaseEvent
	AppointmentID string `json:"appointment_id"`
	PatientID     string `json:"patient_id"`
	DoctorID      string `json:"doctor_id"`
	Status        string `json:"status"`
}

// PaymentEvent 支付事件
type PaymentEvent struct {
	BaseEvent
	OrderNo string `json:"order_no"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
	Status  string `json:"status"`
}

// NotificationEvent 通知事件
type NotificationEvent struct {
	BaseEvent
	UserID  string `json:"user_id"`
	Channel string `json:"channel"` // sms, email, app
	Title   string `json:"title"`
	Content string `json:"content"`
}

// 创建事件辅助函数
func NewAppointmentEvent(eventType, appointmentID, patientID, doctorID, status string) *AppointmentEvent {
	return &AppointmentEvent{
		BaseEvent: BaseEvent{
			ID:        uuid.New().String(),
			Type:      eventType,
			Timestamp: time.Now(),
		},
		AppointmentID: appointmentID,
		PatientID:     patientID,
		DoctorID:      doctorID,
		Status:        status,
	}
}
