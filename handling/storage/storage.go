package storage

import "sync"

type Profile struct {
	URL string
}

var (
	seenProfiles = make(map[string]bool)
	storageMutex sync.RWMutex
)

func IsDuplicate(url string) bool {
	storageMutex.RLock()
	defer storageMutex.RUnlock()
	return seenProfiles[url]
}

func Save(url string) {
	storageMutex.Lock()
	defer storageMutex.Unlock()
	seenProfiles[url] = true
}

func GetAll() []string {
	storageMutex.RLock()
	defer storageMutex.RUnlock()

	urls := make([]string, 0, len(seenProfiles))
	for url := range seenProfiles {
		urls = append(urls, url)
	}
	return urls
}

func Clear() {
	storageMutex.Lock()
	defer storageMutex.Unlock()
	seenProfiles = make(map[string]bool)
}
