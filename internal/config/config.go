package config

// RedisConfig Redis 连接配置
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

// RabbitMQConfig RabbitMQ 连接配置
type RabbitMQConfig struct {
	Host     string
	Port     int
	Username string
	Password string
}
