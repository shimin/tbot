package tbot

import (
	"sync"

	"gitlab.com/tehidev/go/tbot/language"
)

type Action func(ctx *Context) error

type ActionParams map[string]string

type Runtime struct {
	desc *Description

	storage RuntimeStorage

	defaultLanguage language.Code

	printError func(error)

	actions map[string]Action

	wg sync.WaitGroup
	mx *valueMutex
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
	cursor.ActionName = ""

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

	if update.MyChatMember != nil {
		if update.MyChatMember.NewChatMember != nil {
			switch update.MyChatMember.NewChatMember.Status {
			case ChatMemberLeft, ChatMemberBanned:
				return r.storage.DelCursor(chat.ID)
			}
		}
		return nil
	}

	cursor, err := r.storage.GetCursor(chat.ID)
	if err != nil {
		return &ErrRuntime{
			Err:    err,
			Update: update,
			Cursor: &Cursor{ChatID: chat.ID},
		}
	}
	if cursor == nil {
		if update.Message != nil && update.Message.LeftChatMember != nil {
			return nil
		}
		cursor = &Cursor{
			New:        true,
			ChatID:     chat.ID,
			Language:   update.User().LanguageCode,
			StoryName:  StartStory,
			StoryLine:  0,
			ActionName: "",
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
			if cursor.ActionName != "" {
				valid = line.ActionName == cursor.ActionName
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
	cursor.ActionName = line.ActionName

	if err := r.storage.PutCursor(cursor); err != nil {
		return err
	}

	action := r.actions[line.ActionName]

	ctx := &Context{
		runtime: r,
		Cursor:  cursor,
		Update:  update,
		Params:  line.ActionParams[cursor.Language],
	}

	if err := action(ctx); err != nil {
		return err
	}

	if ctx.nextLine {
		cursor.StoryLine++
		if cursor.StoryLine < len(lines) {
			line = lines[cursor.StoryLine]

			cursor.ActionName = line.ActionName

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
	cursor.ActionName = ""

	if update == nil {
		if err := r.storage.PutCursor(cursor); err != nil {
			return err
		}
	}

	return r.serveCursor(cursor, update)
}
