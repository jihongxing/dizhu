package deps

type State string

const (
	StateDisabled State = "disabled"
	StateReady    State = "ready"
	StateFailed   State = "failed"
)

type Status struct {
	Enabled bool  `json:"enabled"`
	State   State `json:"state"`
}
