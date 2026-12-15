// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"errors"
	"testing"
	"time"

	"github.com/chnsz/go-prompt"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/config"
	"hwcloudcli/util"
)

func TestPromptComplete(t *testing.T) {
	document := prompt.Document{Text: util.NullString}
	isNeedPrint := prompt.IsNeedPrint
	prompt.IsNeedPrint = true
	complete := PromptComplete(document)
	assert.True(t, len(complete) >= 6)
	assert.False(t, prompt.IsNeedPrint)
	prompt.IsNeedPrint = isNeedPrint

	document.Text = "con"
	isControlC := prompt.IsControlC
	prompt.IsControlC = true
	complete = PromptComplete(document)
	assert.True(t, len(complete) >= 6)
	assert.False(t, prompt.IsControlC)
	prompt.IsControlC = isControlC

	previousTextLen = len(document.Text) + 1
	complete = PromptComplete(document)
	assert.Nil(t, complete)

	previousText = document.Text
	previousBeforeCursor = "c"
	complete = PromptComplete(document)
	assert.Nil(t, complete)
	util.SetLanguageVars(util.LangCn)
}

func TestResetTimeoutMap(t *testing.T) {
	tempReadTimeout := config.TimeoutMap[config.ReadTimeoutOldParam]
	tempConnectTimeout := config.TimeoutMap[config.ConnectTimeoutOldParam]
	config.TimeoutMap[config.ReadTimeoutOldParam] = 50 * time.Second
	config.TimeoutMap[config.ConnectTimeoutOldParam] = 51 * time.Second
	resetTimeoutMap()
	assert.Equal(t, config.DefaultReadTimeout*time.Second, config.TimeoutMap[config.ReadTimeoutOldParam])
	assert.Equal(t, config.DefaultConnectTimeout*time.Second, config.TimeoutMap[config.ConnectTimeoutOldParam])
	config.TimeoutMap[config.ReadTimeoutOldParam] = tempReadTimeout
	config.TimeoutMap[config.ConnectTimeoutOldParam] = tempConnectTimeout
}

func TestPrintSplitError(t *testing.T) {
	printSplitError(errors.New("EOF found when expecting closing quote"))
	printSplitError(errors.New("error"))
}

func TestExecutor(t *testing.T) {
	Executor("log list --help")
	assert.True(t, true)
	Executor("log list --help --help")
	assert.True(t, true)
	// 执行中调用model.SetGlobalModeFromConfiguration方法会根据系统语言修改全局变量的语言设置，执行完成后修改回中文，避免不支持英文的服务，APIE接口调用失败
	util.SetLanguageVars(util.LangCn)
}
