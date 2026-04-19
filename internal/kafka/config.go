package kafka

type Config struct {
	Brokers    []string
	BatchSize  int
	Topic      string
	GroupID    string
}