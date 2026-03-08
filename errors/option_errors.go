package errors

import (
	"net/http"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

const ModuleOption = 30

var (
	ErrOptionNotFound = errcode.Register(errcode.New(
		ModuleOption, 1001, "options",
		"error.options.not_found", "配置不存在",
		http.StatusNotFound,
	))
	ErrKeyExists = errcode.Register(errcode.New(
		ModuleOption, 1002, "options",
		"error.options.key_exists", "配置键已存在",
		http.StatusConflict,
	))
)
