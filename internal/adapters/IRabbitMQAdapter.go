package adapters

// IRabbitMQAdapter define o contrato para publicação em filas.
type IRabbitMQAdapter interface {
	PublishToQueue(queueName string, message []byte) error
}