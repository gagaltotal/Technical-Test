package utils

import "sync"

var (
	blacklist = make(map[string]bool)
	mutex     sync.Mutex
)

func BlacklistToken(token string) {
	mutex.Lock()
	defer mutex.Unlock()
	blacklist[token] = true
}

func IsBlacklisted(token string) bool {
	mutex.Lock()
	defer mutex.Unlock()
	return blacklist[token]
}
