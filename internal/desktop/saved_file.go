package desktop

import "sync"

type savedFile struct {
	home  string
	mutex sync.Mutex
}

func (file *savedFile) read() (savedSettings, error) {
	file.mutex.Lock()
	defer file.mutex.Unlock()
	return readSettings(file.home)
}

func (file *savedFile) update(change func(saved *savedSettings)) error {
	file.mutex.Lock()
	defer file.mutex.Unlock()
	saved, err := readSettings(file.home)
	if err != nil {
		return err
	}
	change(&saved)
	return writeSettings(file.home, saved)
}
