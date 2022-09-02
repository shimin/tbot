package tbot

import (
	"sync"

	"gitlab.com/tehidev/lib/tbot/language"
)

type Handler func(ctx *Context) error

type HandlerParams map[string]string

type Runtime struct {
	desc *Description

	storage RuntimeStorage

	defaultLanguage language.Code

	printError func(error)

	handlers map[string]Handler

	wg sync.WaitGroup
	mx *multiMutex
}

func (r *Runtime) Wait() {
	r.wg.Wait()
}

func (r *Runtime) OnTBotError(err error) {
	r.printError(err)
}

func (r *Runtime) Call(chatID int64, scriptName string) error {
	r.wg.Add(1)
	defer r.wg.Done()

	defer r.mx.Lock(chatID)()

	cursor, err := r.storage.GetCursor(chatID)
	if err != nil {
		return &ErrRuntime{
			Err:    err,
			Cursor: &Cursor{ChatID: chatID, ScriptName: scriptName},
		}
	}
	if cursor == nil {
		cursor = &Cursor{ChatID: chatID}
	}

	cursor.ScriptName = scriptName
	cursor.ScriptLine = 0
	cursor.HandlerName = ""

	if err = r.storage.PutCursor(cursor); err != nil {
		return &ErrRuntime{Err: err, Cursor: cursor}
	}

	return r.serveCursorWithError(cursor, nil)
}

func (r *Runtime) ServeUpdate(update *Update) error {
	r.wg.Add(1)
	defer r.wg.Done()

	chat := update.Chat()
	defer r.mx.Lock(chat.ID)()

	cursor, err := r.storage.GetCursor(chat.ID)
	if err != nil {
		return &ErrRuntime{
			Err:    err,
			Update: update,
			Cursor: &Cursor{ChatID: chat.ID},
		}
	}
	if cursor == nil {
		cursor = &Cursor{
			New:         true,
			ChatID:      chat.ID,
			Language:    update.User().LanguageCode,
			ScriptName:  StartScriptName,
			ScriptLine:  0,
			HandlerName: "",
		}
	}
	return r.serveCursorWithError(cursor, update)
}

func (r *Runtime) serveCursorWithError(cursor *Cursor, update *Update) error {
	if err := r.serveCursor(cursor, update); err != nil {
		return &ErrRuntime{
			Err:    err,
			Cursor: cursor,
			Update: update,
		}
	}
	return nil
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

	handler := r.handlers[line.HandlerName]

	ctx := &Context{
		runtime: r,
		Cursor:  cursor,
		Update:  update,
		Params:  line.HandlerParams[cursor.Language],
	}

	if err := handler(ctx); err != nil {
		return err
	}

	if ctx.nextLine {
		cursor.ScriptLine++
		if cursor.ScriptLine < len(lines) {
			line = lines[cursor.ScriptLine]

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
	return r.moveToScript(DefaultScriptName, cursor, update)
}

func (r *Runtime) moveToScript(scriptName string, cursor *Cursor, update *Update) error {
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
