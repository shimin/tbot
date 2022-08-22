package tbot

import "gitlab.com/tehidev/tbot/language"

type Handler func(ctx *Context, props HandlerProps) error

type HandlerProps map[string]string

type Runtime struct {
	desc *Description

	storage RuntimeStorage

	defaultLanguage language.Code

	printError func(error)

	handlers map[string]Handler
}

func (r *Runtime) OnTBotError(err error) {
	r.printError(err)
}

func (r *Runtime) ServeUpdate(update *Update) error {
	user := update.FromUser()
	cursor, err := r.storage.GetCursor(user.ID)
	if err != nil {
		return err
	}
	if cursor == nil {
		cursor = &Cursor{
			ByUpdate:    true,
			UserID:      user.ID,
			Language:    user.LanguageCode,
			ScriptName:  startScriptName,
			ScriptLine:  0,
			HandlerName: "",
		}
		if err = r.storage.PutCursor(user.ID, cursor); err != nil {
			return err
		}
	}
	return r.serveCursor(user.ID, cursor, update)
}

func (r *Runtime) serveCursor(userID int64, cursor *Cursor, update *Update) error {
	if !r.desc.HasLanguage(cursor.Language) {
		cursor.Language = r.defaultLanguage
	}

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
		return r.moveToDefaultScript(userID, cursor, update)
	}

	if line.IsScript {
		return r.moveToScript(line.ScriptName, userID, cursor, update)
	}

	ctx := &Context{
		runtime: r,
		Cursor:  cursor,
	}
	if cursor.ByUpdate {
		ctx.Update = update
	}

	handler := r.handlers[line.HandlerName]
	handlerProps := line.HandlerProps[ctx.Cursor.Language]

	err := handler(ctx, handlerProps)
	if err != nil {
		return err
	}

	if ctx.nextLine {
		ctx.Cursor.ScriptLine++
		if ctx.Cursor.ScriptLine < len(lines) {
			line = lines[ctx.Cursor.ScriptLine]

			cursor.ByUpdate = false
			cursor.HandlerName = line.HandlerName

			if err := r.storage.PutCursor(userID, cursor); err != nil {
				return err
			}
			return r.serveCursor(userID, cursor, nil)
		}
		return r.moveToDefaultScript(userID, cursor, nil)
	}

	if ctx.nextScript != "" {
		return r.moveToScript(ctx.nextScript, userID, cursor, nil)
	}

	return nil
}

func (r *Runtime) moveToDefaultScript(userID int64, cursor *Cursor, update *Update) error {
	return r.moveToScript(defaultScriptName, userID, cursor, update)
}

func (r *Runtime) moveToScript(scriptName string, userID int64, cursor *Cursor, update *Update) error {
	cursor.ByUpdate = update != nil
	cursor.ScriptName = scriptName
	cursor.ScriptLine = 0
	cursor.HandlerName = ""

	if err := r.storage.PutCursor(userID, cursor); err != nil {
		return err
	}
	return r.serveCursor(userID, cursor, update)
}
