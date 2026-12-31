package autoclonectx

// Draft records a service version created by --autoclone during command execution.
type Draft struct {
	SourceVersion int
	DraftVersion  int
}

var current *Draft

// Reset clears any recorded autoclone draft. Call at the start of each command.
func Reset() {
	current = nil
}

// Record stores the versions involved in an autoclone.
func Record(sourceVersion, draftVersion int) {
	current = &Draft{
		SourceVersion: sourceVersion,
		DraftVersion:  draftVersion,
	}
}

// Get returns the most recent autoclone draft, if any.
func Get() (Draft, bool) {
	if current == nil {
		return Draft{}, false
	}
	return *current, true
}