package config

type ServerConfig struct {
	MaxWorkers int64
}

// абстракция для конфига
type ServerConfigInterface interface {
	GetMaxWorkers() int64
}

func (c *ServerConfig) GetMaxWorkers() int64 {
	return c.MaxWorkers
}

func NewServerConfig(MaxWorkers int64) *ServerConfig {
	return &ServerConfig{
		MaxWorkers: MaxWorkers,
	}
}
