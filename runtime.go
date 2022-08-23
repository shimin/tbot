package tbot

import (
	"sync"

	"gitlab.com/tehidev/tbot/language"
)

type Handler func(ctx *Context, props HandlerProps) error

type HandlerProps map[string]string

type Runtime struct {
	desc *Description

	storage RuntimeStorage

	defaultLanguage language.Code

	printError func(error)

	handlers map[string]Handler

	wg sync.WaitGroup
}

func (r *Runtime) Wait() {
	r.wg.Wait()
}

func (r *Runtime) OnTBotError(err error) {
	r.printError(err)
}

func (r *Runtime) ServeUpdate(update *Update) error {
	r.wg.Add(1)
	defer r.wg.Done()

	user := update.FromUser()
	cursor, err := r.storage.GetCursor(user.ID)
	if err != nil {
		return err
	}
	if cursor == nil {
		cursor = &Cursor{
			OnUpdate:    true,
			UserID:      user.ID,
			Language:    user.LanguageCode,
			ScriptName:  startScriptName,
			ScriptLine:  0,
			HandlerName: "",
		}
	}
	return r.serveCursor(cursor, update)
}

func (r *Runtime) serveCursor(cursor *Cursor, update *Update) error {
	var line *ScriptLine

	lines, valid := r.desc.Scripts[cursor.ScriptName]
	if valid {
		valid = cursor.ScriptLine < len(lines)
		if valid {
			line = lines[cursor.ScriptLine]
			if cursor.HandlerName != "" {
				valid = line.HandlerName == cursor.HandlerName
			}
		}
	}
	if !valid {
		return r.moveToDefaultScript(cursor, update)
	}

	if line.IsScript {
		return r.moveToScript(line.ScriptName, cursor, update)
	}

	if !r.desc.HasLanguage(cursor.Language) {
		cursor.Language = r.defaultLanguage
	}
	cursor.HandlerName = line.HandlerName

	if err := r.storage.PutCursor(cursor); err != nil {
		return err
	}

	ctx := &Context{
		runtime: r,
		Cursor:  cursor,
	}
	if cursor.OnUpdate {
		ctx.Update = update
	}

	handler := r.handlers[line.HandlerName]
	handlerProps := line.HandlerProps[cursor.Language]

	if err := handler(ctx, handlerProps); err != nil {
		return err
	}

	if ctx.nextLine {
		cursor.ScriptLine++
		if cursor.ScriptLine < len(lines) {
			line = lines[cursor.ScriptLine]

			cursor.OnUpdate = false
			cursor.HandlerName = line.HandlerName

			if err := r.storage.PutCursor(cursor); err != nil {
				return err
			}
			return r.serveCursor(cursor, nil)
		}
		return r.moveToDefaultScript(cursor, nil)
	}

	if ctx.nextScript != "" {
		return r.moveToScript(ctx.nextScript, cursor, nil)
	}

	return nil
}

func (r *Runtime) moveToDefaultScript(cursor *Cursor, update *Update) error {
	return r.moveToScript(defaultScriptName, cursor, update)
}

func (r *Runtime) moveToScript(scriptName string, cursor *Cursor, update *Update) error {
	cursor.OnUpdate = update != nil
	cursor.ScriptName = scriptName
	cursor.ScriptLine = 0
	cursor.HandlerName = ""

	if update == nil {
		if err := r.storage.PutCursor(cursor); err != nil {
			return err
		}
	}

	return r.serveCursor(cursor, update)
}
