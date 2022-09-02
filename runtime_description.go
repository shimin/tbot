package tbot

import (
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"gitlab.com/tehidev/lib/tbot/language"
)

const (
	StartStory   = "start"
	DefaultStory = "default"
)

type Description struct {
	FileStories map[string][]interface{}            `yaml:"stories"`
	FileStrings map[string]map[language.Code]string `yaml:"strings"`

	Stories map[string][]*StoryLine `yaml:"-"`

	Handlers  []string        `yaml:"-"`
	Languages []language.Code `yaml:"-"`

	DefaultLanguage language.Code
}

func (d *Description) HasStory(storyName string) bool {
	_, ok := d.Stories[storyName]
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

type StoryLine struct {
	IsStory       bool
	StoryName     string
	HandlerName   string
	HandlerParams map[language.Code]HandlerParams
}

func ParseDescription(data []byte, defaultLanguage language.Code) (*Description, error) {
	var desc Description

	if err := yaml.Unmarshal(data, &desc); err != nil {
		return nil, err
	}

	desc.Stories = make(map[string][]*StoryLine)
	desc.Handlers = []string{}
	desc.Languages = []language.Code{}
	desc.DefaultLanguage = defaultLanguage

	if err := desc.checkExistingStory(StartStory); err != nil {
		return nil, err
	}
	if err := desc.checkExistingStory(DefaultStory); err != nil {
		return nil, err
	}

	desc.findStringsLanguages()

	for storyName, rawLines := range desc.FileStories {
		storyLines, err := desc.parseRawStoryLines(rawLines)
		if err != nil {
			return nil, fmt.Errorf("story '%s': %s", storyName, err)
		}
		desc.Stories[storyName] = storyLines
	}

	if err := desc.checkStoriesLinks(); err != nil {
		return nil, err
	}

	return &desc, nil
}

func (d *Description) checkExistingStory(name string) error {
	if lines, ok := d.FileStories[name]; ok {
		if len(lines) == 0 {
			return fmt.Errorf("empty '%s' story", name)
		}
		return nil
	}
	return fmt.Errorf("need '%s' story", name)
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

func (d *Description) parseRawStoryLines(rawLines []interface{}) ([]*StoryLine, error) {
	lines := make([]*StoryLine, len(rawLines))
	for i, rawLine := range rawLines {
		line, err := d.parseRawStoryLine(rawLine)
		if err != nil {
			return nil, fmt.Errorf("line %d: %s", i, err)
		}
		lines[i] = line
	}
	return lines, nil
}

func (d *Description) parseRawStoryLine(rawLine interface{}) (*StoryLine, error) {
	if name, ok := rawLine.(string); ok {
		line := &StoryLine{
			IsStory:   true,
			StoryName: name,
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
			line := &StoryLine{
				IsStory:       false,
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

func (d *Description) checkStoriesLinks() error {
	for storyName, lines := range d.Stories {
		if len(lines) == 0 {
			return fmt.Errorf("story '%s': doesn't have lines", storyName)
		}
		for i, line := range lines {
			if line.IsStory {
				_, ok := d.Stories[line.StoryName]
				if !ok {
					return fmt.Errorf("story '%s': line: '%d': story '%s' not found", storyName, i, line.StoryName)
				}
			}
		}
	}
	return nil
}
