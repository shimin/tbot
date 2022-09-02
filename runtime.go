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

func (r *Runtime) Call(chatID int64, storyName string) error {
	r.wg.Add(1)
	defer r.wg.Done()

	defer r.mx.Lock(chatID)()

	cursor, err := r.storage.GetCursor(chatID)
	if err != nil {
		return &ErrRuntime{
			Err:    err,
			Cursor: &Cursor{ChatID: chatID, StoryName: storyName},
		}
	}
	if cursor == nil {
		cursor = &Cursor{ChatID: chatID}
	}

	cursor.StoryName = storyName
	cursor.StoryLine = 0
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
			StoryName:   StartStory,
			StoryLine:   0,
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
	var line *StoryLine

	lines, valid := r.desc.Stories[cursor.StoryName]
	if valid {
		valid = cursor.StoryLine < len(lines)
		if valid {
			line = lines[cursor.StoryLine]
			if cursor.HandlerName != "" {
				valid = line.HandlerName == cursor.HandlerName
			}
		}
	}
	if !valid {
		return r.moveToDefaultStory(cursor, update)
	}

	if line.IsStory {
		return r.moveToStory(line.StoryName, cursor, update)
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
		cursor.StoryLine++
		if cursor.StoryLine < len(lines) {
			line = lines[cursor.StoryLine]

			cursor.HandlerName = line.HandlerName

			if err := r.storage.PutCursor(cursor); err != nil {
				return err
			}
			return r.serveCursor(cursor, nil)
		}
		return r.moveToDefaultStory(cursor, nil)
	}

	if ctx.nextStory != "" {
		return r.moveToStory(ctx.nextStory, cursor, nil)
	}

	return nil
}

func (r *Runtime) moveToDefaultStory(cursor *Cursor, update *Update) error {
	return r.moveToStory(DefaultStory, cursor, update)
}

func (r *Runtime) moveToStory(storyName string, cursor *Cursor, update *Update) error {
	cursor.StoryName = storyName
	cursor.StoryLine = 0
	cursor.HandlerName = ""

	if update == nil {
		if err := r.storage.PutCursor(cursor); err != nil {
			return err
		}
	}

	return r.serveCursor(cursor, update)
}
