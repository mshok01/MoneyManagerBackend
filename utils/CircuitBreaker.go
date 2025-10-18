// CircuitBreaker.go
package utils

import log "github.com/sirupsen/logrus"

type CircuitBreaker struct {
	name          string
	maxIterations int
	currentCount  int
}

func InitCircuitBreaker(name string, maxIterations int) *CircuitBreaker {
	return &CircuitBreaker{name: name, maxIterations: maxIterations}
}

func (cb *CircuitBreaker) IncrementAndBreak() bool {
	cb.currentCount++
	shouldBreak := cb.currentCount >= cb.maxIterations
	if shouldBreak {
		log.Warnf("CircuitBreaker:BREAK name: %s, iterations: %d", cb.name, cb.currentCount)
	}
	return shouldBreak
}

