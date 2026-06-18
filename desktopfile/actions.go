package desktopfile

import "strings"

type Action struct {
	ID   string
	Name string
	Exec string
}

func (f *File) Actions() []Action {
	var actions []Action
	for _, section := range f.sections {
		if !strings.HasPrefix(section.Name, ActionSectionStart) {
			continue
		}
		id := strings.TrimPrefix(section.Name, ActionSectionStart)
		name, hasName := section.Get("Name")
		execLine, hasExec := section.Get("Exec")
		if id == "" || !hasName || name == "" || !hasExec || execLine == "" {
			continue
		}
		actions = append(actions, Action{
			ID:   id,
			Name: name,
			Exec: execLine,
		})
	}
	return actions
}
