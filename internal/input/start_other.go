//go:build !darwin && !linux

package input

// Start reports that this platform has no capture backend.
func Start(s *State) {
	s.SetProblem("This platform is not supported yet.")
}

// RequestAccess does nothing on this platform.
func RequestAccess() {}
