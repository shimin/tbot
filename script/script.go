package script

import (
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type descriptionFile struct {
	FileScripts map[string][]interface{}       `yaml:"scripts"`
	FileStrings map[string]map[Language]string `yaml:"strings"`
}

type Description struct {
	*descriptionFile

	Scripts map[string][]*ScriptLine

	DefaultScriptName string

	Languages []Language
}

type Language string

type ScriptLine struct {
	IsScript     bool
	ScriptName   string
	HandlerName  string
	HandlerProps map[Language]HandlerProps
}

type HandlerProps map[string]string

func ParseDescription(data []byte) (*Description, error) {
	var file descriptionFile

	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, err
	}

	desc := &Description{
		descriptionFile: &file,

		Scripts: make(map[string][]*ScriptLine),
	}

	if err := desc.checkStartScript(); err != nil {
		return nil, err
	}
	if err := desc.findDefaultScript(); err != nil {
		return nil, err
	}

	desc.findStringsLanguages()

	for scriptName, rawLines := range desc.FileScripts {
		scriptLines, err := desc.parseRawScriptLines(rawLines)
		if err != nil {
			return nil, fmt.Errorf("script '%s': %s", scriptName, err)
		}
		desc.Scripts[scriptName] = scriptLines
	}

	if err := desc.checkScriptsLinks(); err != nil {
		return nil, err
	}

	desc.descriptionFile = nil

	return desc, nil
}

func (d *Description) checkStartScript() error {
	if lines, ok := d.FileScripts["start"]; ok {
		if len(lines) == 0 {
			return errors.New("empty start script")
		}
		return nil
	}
	return errors.New("need start script")
}

func (d *Description) findDefaultScript() error {
	d.DefaultScriptName = "start"
	if lines, ok := d.FileScripts["default"]; ok {
		if len(lines) > 1 {
			return errors.New("too long default script")
		}
		if len(lines) > 0 {
			name, ok := lines[0].(string)
			if !ok || name == "" {
				return errors.New("need script name in default script")
			}
			d.DefaultScriptName = name
		}
	}
	if d.FileScripts[d.DefaultScriptName] == nil {
		return fmt.Errorf("default script '%s' not found", d.DefaultScriptName)
	}
	return nil
}

func (d *Description) findStringsLanguages() {
	languages := map[Language]struct{}{}
	for _, langValue := range d.FileStrings {
		for lang := range langValue {
			languages[lang] = struct{}{}
		}
	}
	d.Languages = make([]Language, 0, len(languages))
	for lang := range languages {
		d.Languages = append(d.Languages, lang)
	}
}

func (d *Description) parseRawScriptLines(rawLines []interface{}) ([]*ScriptLine, error) {
	lines := make([]*ScriptLine, len(rawLines))
	for i, rawLine := range rawLines {
		line, err := d.parseRawScriptLine(rawLine)
		if err != nil {
			return nil, fmt.Errorf("line %d: %s", i+1, err)
		}
		lines[i] = line
	}
	return lines, nil
}

func (d *Description) parseRawScriptLine(rawLine interface{}) (*ScriptLine, error) {
	if name, ok := rawLine.(string); ok {
		line := &ScriptLine{
			IsScript:   true,
			ScriptName: name,
		}
		return line, nil
	}
	if handler, ok := rawLine.(map[string]interface{}); ok {
		if len(handler) > 1 {
			return nil, errors.New("invald handler length")
		}
		for handlerName, handlerAttributes := range handler {
			props, err := d.parseHandlerProps(handlerAttributes)
			if err != nil {
				return nil, fmt.Errorf("handler '%s': %s", handlerName, err)
			}
			line := &ScriptLine{
				IsScript:     false,
				HandlerName:  handlerName,
				HandlerProps: props,
			}
			return line, nil
		}
	}
	return nil, errors.New("invalid handler")
}

func (d *Description) parseHandlerProps(handlerAttributes interface{}) (map[Language]HandlerProps, error) {
	if handlerAttributes == nil {
		langProps := make(map[Language]HandlerProps)
		for _, lang := range d.Languages {
			langProps[lang] = make(HandlerProps)
		}
		return langProps, nil
	}

	if values, ok := handlerAttributes.(map[string]interface{}); ok {
		langProps := make(map[Language]HandlerProps)

		for _, lang := range d.Languages {
			props := make(HandlerProps)

			for key, iVal := range values {
				val := fmt.Sprint(iVal)

				if strings.HasPrefix(val, "$") {
					langValue, ok := d.FileStrings[val[1:]]
					if !ok {
						return nil, fmt.Errorf("key '%s': string '%s' not found in strings section", key, val[1:])
					}
					if value, ok := langValue[lang]; ok {
						props[key] = value
					} else {
						for _, value := range langValue {
							props[key] = value
							break
						}
					}
				} else {
					props[key] = val
				}

				langProps[lang] = props
			}
		}

		return langProps, nil
	}

	return nil, errors.New("invalid props")
}

func (d *Description) checkScriptsLinks() error {
	for scriptName, lines := range d.Scripts {
		if len(lines) == 0 {
			return fmt.Errorf("script '%s': doesn't have lines", scriptName)
		}
		for i, line := range lines {
			if line.IsScript {
				_, ok := d.Scripts[line.ScriptName]
				if !ok {
					return fmt.Errorf("script '%s': line: '%d': script '%s' not found", scriptName, i+1, line.ScriptName)
				}
			}
		}
	}
	return nil
}
