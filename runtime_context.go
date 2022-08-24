package tbot

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type Context struct {
	runtime *Runtime

	Cursor *Cursor
	Update *Update

	Params HandlerParams

	nextLine   bool
	nextScript string
}

func (ctx *Context) Param(key string) string {
	return ctx.Params[key]
}

func (ctx *Context) ParamDuration(key string) (time.Duration, error) {
	return time.ParseDuration(ctx.Params[key])
}

func (ctx *Context) Next() error {
	ctx.nextLine = true
	return nil
}

func (ctx *Context) Jump(scriptName string) error {
	if !ctx.runtime.desc.HasScript(scriptName) {
		return fmt.Errorf("script '%s' not found", scriptName)
	}
	ctx.nextScript = scriptName
	return nil
}

func (ctx *Context) JumpParam(scriptParamName string) error {
	return ctx.Jump(ctx.Param(scriptParamName))
}

func (ctx *Context) GetData(key string) ([]byte, error) {
	return ctx.runtime.storage.GetData(ctx.Cursor.UserID, key)
}

func (ctx *Context) SetData(key string, data []byte) error {
	return ctx.runtime.storage.PutData(ctx.Cursor.UserID, key, data)
}

func (ctx *Context) GetString(key string) (string, error) {
	data, err := ctx.runtime.storage.GetData(ctx.Cursor.UserID, key)
	if data != nil {
		return string(data), nil
	}
	return "", err
}

func (ctx *Context) SetString(key string, value string) error {
	return ctx.runtime.storage.PutData(ctx.Cursor.UserID, key, []byte(value))
}

func (ctx *Context) GetInt64(key string) (int64, error) {
	s, err := ctx.GetString(key)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(s, 10, 64)
}

func (ctx *Context) SetInt64(key string, value int64) error {
	s := strconv.FormatInt(value, 10)
	return ctx.SetString(key, s)
}

func (ctx *Context) GetJSON(key string, dst interface{}) error {
	data, err := ctx.GetData(key)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dst)
}

func (ctx *Context) SetJSON(key string, src interface{}) error {
	data, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return ctx.SetData(key, data)
}

func (ctx *Context) DelData(key string) error {
	return ctx.runtime.storage.DelData(ctx.Cursor.UserID, key)
}
