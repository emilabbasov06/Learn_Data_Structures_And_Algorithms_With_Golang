package main

import "fmt"

type PaymentConfig struct {
	apiKey           string
	merchantID       string
	currency         string
	transactionLimit int
}

type PaymentProcessor struct {
	config PaymentConfig
}

func NewPaymentProcessor(config PaymentConfig) *PaymentProcessor {
	return &PaymentProcessor{
		config: config,
	}
}

func (pr *PaymentProcessor) PaymentProcess(amount int) error {
	if amount > pr.config.transactionLimit {
		return fmt.Errorf("transaction limit exceeded")
	}

	fmt.Println("Processing payment in", pr.config.currency)

	return nil
}

func main() {
	config := PaymentConfig{
		apiKey:           "secret-key",
		merchantID:       "merchant-123",
		currency:         "USD",
		transactionLimit: 1000,
	}

	pr := NewPaymentProcessor(config)
	if err := pr.PaymentProcess(500); err != nil {
		fmt.Println(err)
	}
}
