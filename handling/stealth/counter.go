package stealth

import "sync"

var (
	dailyConnections int
	connMutex        sync.Mutex
)

const DAILY_LIMIT = 5

func CanSendConnection() bool {
	connMutex.Lock()
	defer connMutex.Unlock()
	return dailyConnections < DAILY_LIMIT
}

func IncrementConnections() {
	connMutex.Lock()
	defer connMutex.Unlock()
	dailyConnections++
}

func ResetConnections() {
	connMutex.Lock()
	defer connMutex.Unlock()
	dailyConnections = 0
}

func GetConnectionCount() int {
	connMutex.Lock()
	defer connMutex.Unlock()
	return dailyConnections
}
