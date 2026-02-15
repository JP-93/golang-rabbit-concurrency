// internal/rabbitmq/rabbitmq_test.go
package rabbitmq

import (
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockChannel struct {
	mock.Mock
}

func (m *MockChannel) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
	args_mock := m.Called(name, durable, autoDelete, exclusive, noWait, args)
	return args_mock.Get(0).(amqp.Queue), args_mock.Error(1)
}

func (m *MockChannel) Publish(exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error {
	return m.Called(exchange, key, mandatory, immediate, msg).Error(0)
}

func (m *MockChannel) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
	args_mock := m.Called(queue, consumer, autoAck, exclusive, noLocal, noWait, args)
	return args_mock.Get(0).(<-chan amqp.Delivery), args_mock.Error(1)
}

func (m *MockChannel) Qos(prefetchCount, prefetchSize int, global bool) error {
	return m.Called(prefetchCount, prefetchSize, global).Error(0)
}

func (m *MockChannel) Close() error {
	return m.Called().Error(0)
}

func TestPublishSuccess(t *testing.T) {
	mockChannel := new(MockChannel)
	mockChannel.On("QueueDeclare", "test-queue", true, false, false, false, mock.Anything).
		Return(amqp.Queue{Name: "test-queue"}, nil)
	mockChannel.On("Publish", "", "test-queue", false, false, mock.Anything).
		Return(nil)

	r := &RabbitMQSource{
		Channel:      mockChannel,
		QueueOutName: "test-queue",
	}

	err := r.Publish(map[string]string{"key": "value"})
	assert.NoError(t, err)
	mockChannel.AssertExpectations(t)
}

func TestPublishQueueDeclareError(t *testing.T) {
	mockChannel := new(MockChannel)
	mockChannel.On("QueueDeclare", "test-queue", true, false, false, false, mock.Anything).
		Return(amqp.Queue{}, assert.AnError)

	r := &RabbitMQSource{
		Channel:      mockChannel,
		QueueOutName: "test-queue",
	}

	err := r.Publish(map[string]string{"key": "value"})
	assert.Error(t, err)
	mockChannel.AssertExpectations(t)
}

func TestPublishMarshalError(t *testing.T) {
	mockChannel := new(MockChannel)
	mockChannel.On("QueueDeclare", "test-queue", true, false, false, false, mock.Anything).
		Return(amqp.Queue{Name: "test-queue"}, nil)

	r := &RabbitMQSource{
		Channel:      mockChannel,
		QueueOutName: "test-queue",
	}
	err := r.Publish(make(chan int))
	assert.Error(t, err)
}

func TestPublishError(t *testing.T) {
	mockChannel := new(MockChannel)
	mockChannel.On("QueueDeclare", "test-queue", true, false, false, false, mock.Anything).
		Return(amqp.Queue{Name: "test-queue"}, nil)
	mockChannel.On("Publish", "", "test-queue", false, false, mock.Anything).
		Return(assert.AnError)

	r := &RabbitMQSource{
		Channel:      mockChannel,
		QueueOutName: "test-queue",
	}

	err := r.Publish(map[string]string{"key": "value"})
	assert.Error(t, err)
	mockChannel.AssertExpectations(t)
}
