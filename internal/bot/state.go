package bot

import "sync"

// State — per-user input state (Node.js states Map equivalent)
type State struct {
	Action        string
	Phone         string
	Proxy         string
	DeviceModel   string
	DeviceSystem  string
	DeviceApp     string
	DeviceLang    string
	PhoneCodeHash string
	TargetUserID  string
	AddMode       string
}

var (
	statesMu sync.RWMutex
	states   = make(map[string]*State)
)

func SetState(userID string, s *State) {
	statesMu.Lock()
	defer statesMu.Unlock()
	cp := *s
	states[userID] = &cp
}

func GetState(userID string) *State {
	statesMu.RLock()
	defer statesMu.RUnlock()
	return states[userID]
}

func ClearState(userID string) {
	statesMu.Lock()
	defer statesMu.Unlock()
	delete(states, userID)
}
