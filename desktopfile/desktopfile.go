package desktopfile

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	EntrySection       = "Desktop Entry"
	ActionSectionStart = "Desktop Action "
)

type Key struct {
	Name      string
	Value     string
	LineIndex int
}

type Section struct {
	Name      string
	LineIndex int
	Keys      []Key
}

func (s *Section) Get(name string) (string, bool) {
	for _, key := range s.Keys {
		if key.Name == name {
			return key.Value, true
		}
	}
	return "", false
}

type File struct {
	lines           []string
	sections        []Section
	trailingNewline bool
}

func Parse(data []byte) *File {
	text := string(data)
	body := strings.TrimSuffix(text, "\n")
	lines := []string{}
	if body != "" {
		lines = strings.Split(body, "\n")
	}

	desktop := &File{
		lines:           lines,
		trailingNewline: strings.HasSuffix(text, "\n"),
	}

	var current *Section
	for index, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			desktop.sections = append(desktop.sections, Section{
				Name:      strings.TrimSpace(line[1 : len(line)-1]),
				LineIndex: index,
			})
			current = &desktop.sections[len(desktop.sections)-1]
			continue
		}

		if current == nil || !strings.Contains(line, "=") {
			continue
		}

		name, value, _ := strings.Cut(line, "=")
		current.Keys = append(current.Keys, Key{
			Name:      strings.TrimSpace(name),
			Value:     strings.TrimSpace(value),
			LineIndex: index,
		})
	}

	return desktop
}

func Read(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data), nil
}

func FirstInFS(fsys fs.FS, pattern string, skip ...string) (*File, string, error) {
	candidates, err := fs.Glob(fsys, pattern)
	if err != nil {
		return nil, "", err
	}
	sort.Strings(candidates)

	skipSet := map[string]bool{}
	for _, name := range skip {
		skipSet[name] = true
	}

	for _, candidate := range candidates {
		if skipSet[candidate] {
			continue
		}
		data, err := fs.ReadFile(fsys, candidate)
		if err != nil {
			return nil, "", err
		}
		return Parse(data), candidate, nil
	}

	return nil, "", nil
}

func (f *File) Sections() []Section {
	out := make([]Section, len(f.sections))
	copy(out, f.sections)
	return out
}

func (f *File) Section(name string) *Section {
	if section := f.FindSection(name); section != nil {
		return section
	}

	if len(f.lines) > 0 && strings.TrimSpace(f.lines[len(f.lines)-1]) != "" {
		f.lines = append(f.lines, "")
	}

	lineIndex := len(f.lines)
	f.lines = append(f.lines, "["+name+"]")
	f.sections = append(f.sections, Section{Name: name, LineIndex: lineIndex})
	return &f.sections[len(f.sections)-1]
}

func (f *File) FindSection(name string) *Section {
	for i := range f.sections {
		if f.sections[i].Name == name {
			return &f.sections[i]
		}
	}
	return nil
}

func (f *File) Get(sectionName, keyName string) (string, bool) {
	section := f.FindSection(sectionName)
	if section == nil {
		return "", false
	}
	return section.Get(keyName)
}

func (f *File) Set(sectionName, keyName, value string) {
	section := f.Section(sectionName)

	for i := range section.Keys {
		if section.Keys[i].Name == keyName {
			section.Keys[i].Value = value
			f.lines[section.Keys[i].LineIndex] = section.Keys[i].Name + "=" + value
			return
		}
	}

	insertAt := len(f.lines)
	for _, other := range f.sections {
		if other.LineIndex > section.LineIndex && other.LineIndex < insertAt {
			insertAt = other.LineIndex
		}
	}

	f.insertLine(insertAt, keyName+"="+value)
	section.Keys = append(section.Keys, Key{
		Name:      keyName,
		Value:     value,
		LineIndex: insertAt,
	})
}

func (f *File) insertLine(index int, line string) {
	f.lines = append(f.lines, "")
	copy(f.lines[index+1:], f.lines[index:])
	f.lines[index] = line

	for i := range f.sections {
		if f.sections[i].LineIndex >= index {
			f.sections[i].LineIndex++
		}
		for j := range f.sections[i].Keys {
			if f.sections[i].Keys[j].LineIndex >= index {
				f.sections[i].Keys[j].LineIndex++
			}
		}
	}
}

func (f *File) Bytes() []byte {
	text := strings.Join(f.lines, "\n")
	if f.trailingNewline {
		text += "\n"
	}
	return []byte(text)
}

func (f *File) Write(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, f.Bytes(), 0o644)
}
