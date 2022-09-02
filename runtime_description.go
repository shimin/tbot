package tbot

import (
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"gitlab.com/tehidev/lib/tbot/language"
)

const (
	StartScriptName   = "start"
	DefaultScriptName = "default"
)

type Description struct {
	FileScripts map[string][]interface{}            `yaml:"scripts"`
	FileStrings map[string]map[language.Code]string `yaml:"strings"`

	Scripts map[string][]*ScriptLine `yaml:"-"`

	Handlers  []string        `yaml:"-"`
	Languages []language.Code `yaml:"-"`

	DefaultLanguage language.Code
}

func (d *Description) HasScript(scriptName string) bool {
	_, ok := d.Scripts[scriptName]
	return ok
}

func (d *Description) HasHandler(handlerName string) bool {
	for _, name := range d.Handlers {
		if name == handlerName {
			return true
		}
	}
	return false
}

func (d *Description) HasLanguage(code language.Code) bool {
	for _, lang := range d.Languages {
		if lang == code {
			return true
		}
	}
	return false
}

type ScriptLine struct {
	IsScript      bool
	ScriptName    string
	HandlerName   string
	HandlerParams map[language.Code]HandlerParams
}

func ParseDescription(data []byte, defaultLanguage language.Code) (*Description, error) {
	var desc Description

	if err := yaml.Unmarshal(data, &desc); err != nil {
		return nil, err
	}

	desc.Scripts = make(map[string][]*ScriptLine)
	desc.Handlers = []string{}
	desc.Languages = []language.Code{}
	desc.DefaultLanguage = defaultLanguage

	if err := desc.checkExistingScript(StartScriptName); err != nil {
		return nil, err
	}
	if err := desc.checkExistingScript(DefaultScriptName); err != nil {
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

	return &desc, nil
}

func (d *Description) checkExistingScript(name string) error {
	if lines, ok := d.FileScripts[name]; ok {
		if len(lines) == 0 {
			return fmt.Errorf("empty '%s' script", name)
		}
		return nil
	}
	return fmt.Errorf("need '%s' script", name)
}

func (d *Description) findStringsLanguages() {
	languages := map[language.Code]struct{}{}
	for _, langValue := range d.FileStrings {
		for lang := range langValue {
			languages[lang] = struct{}{}
		}
	}
	d.Languages = make([]language.Code, 0, len(languages))
	for lang := range languages {
		d.Languages = append(d.Languages, lang)
	}
}

func (d *Description) parseRawScriptLines(rawLines []interface{}) ([]*ScriptLine, error) {
	lines := make([]*ScriptLine, len(rawLines))
	for i, rawLine := range rawLines {
		line, err := d.parseRawScriptLine(rawLine)
		if err != nil {
			return nil, fmt.Errorf("line %d: %s", i, err)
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
			d.Handlers = append(d.Handlers, handlerName)

			props, err := d.parseHandlerParams(handlerAttributes)
			if err != nil {
				return nil, fmt.Errorf("handler '%s': %s", handlerName, err)
			}
			line := &ScriptLine{
				IsScript:      false,
				HandlerName:   handlerName,
				HandlerParams: props,
			}
			return line, nil
		}
	}
	return nil, errors.New("invalid handler")
}

func (d *Description) parseHandlerParams(handlerAttributes interface{}) (map[language.Code]HandlerParams, error) {
	if handlerAttributes == nil {
		langProps := make(map[language.Code]HandlerParams)
		for _, lang := range d.Languages {
			langProps[lang] = make(HandlerParams)
		}
		return langProps, nil
	}

	if values, ok := handlerAttributes.(map[string]interface{}); ok {
		langProps := make(map[language.Code]HandlerParams)

		for _, lang := range d.Languages {
			props := make(HandlerParams)

			for key, iVal := range values {
				val := fmt.Sprint(iVal)

				if strings.HasPrefix(val, "$") {
					langValue, ok := d.FileStrings[val[1:]]
					if !ok {
						return nil, fmt.Errorf("key '%s': string '%s' not found in strings section", key, val[1:])
					}
					if value, ok := langValue[lang]; ok {
						props[key] = value
					} else if value, ok = langValue[d.DefaultLanguage]; ok {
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
					return fmt.Errorf("script '%s': line: '%d': script '%s' not found", scriptName, i, line.ScriptName)
				}
			}
		}
	}
	return nil
}
