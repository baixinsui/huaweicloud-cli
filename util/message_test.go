// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

var write = new(bytes.Buffer)

// errorWriter 是一个总是返回错误的 io.Writer，用于测试写入失败时的错误处理路径
type errorWriter struct{}

func (e *errorWriter) Write(p []byte) (n int, err error) {
	return 0, errors.New("write error")
}

func TestInitMsg(t *testing.T) {
	dictCN = make(map[string]string)
	dictEN = make(map[string]string)
	assert.Len(t, dictCN, 0)
	assert.Len(t, dictEN, 0)
	initMsg()
	assert.NotEmpty(t, dictCN)
	assert.Len(t, dictCN, len(dictEN))
	for key := range dictCN {
		_, ok := dictEN[key]
		assert.True(t, ok, "missing EN message for key: %s", key)
	}
}

func TestErrorln(t *testing.T) {
	Errorln(CliErrorType{})
	Errorln("testErrorLn")
}

func TestNoteln(t *testing.T) {
	Noteln("testNoteLn")
}

func TestNoteWithOutLineWrap(t *testing.T) {
	NoteWithOutLineWrap(write, "testNoteLn")
	if !IsWindows() {
		assert.Equal(t, "testNoteLn", write.String())
	}
	write.Reset()
}

func TestInfoln(t *testing.T) {
	Infoln("testInfoLn")
}

func TestWarnln(t *testing.T) {
	WarnMode = false
	Warnln("testWarnLn")
	WarnMode = true
	Warnln("testWarnLn")
}

func TestSetWarnOutput(t *testing.T) {
	originalWarnMode := WarnMode
	originalOutput := warnOutput
	defer func() {
		WarnMode = originalWarnMode
		warnOutput = originalOutput
	}()
	WarnMode = true

	first := &bytes.Buffer{}
	restoreFirst := SetWarnOutput(first)
	Warnln("warn-first")
	WarnPrintf("%s", "warn-printf")
	WarnWithOutLineWrap("warn-nowrap")
	assert.Contains(t, first.String(), "warn-first")
	assert.Contains(t, first.String(), "warn-printf")
	assert.Contains(t, first.String(), "warn-nowrap")

	second := &bytes.Buffer{}
	restoreSecond := SetWarnOutput(second)
	Warnln("warn-second")
	assert.Contains(t, second.String(), "warn-second")
	assert.NotContains(t, first.String(), "warn-second")

	restoreSecond()
	Warnln("warn-back")
	assert.Contains(t, second.String(), "warn-second")
	assert.NotContains(t, first.String(), "warn-second")

	restoreFirst()
	assert.Equal(t, originalOutput, warnOutput)

	WarnMode = false
	silent := &bytes.Buffer{}
	restoreSilent := SetWarnOutput(silent)
	Warnln("warn-silent")
	assert.Empty(t, silent.String())
	restoreSilent()
	assert.Equal(t, originalOutput, warnOutput)
}

func TestInteractWithOutLineWrap(t *testing.T) {
	WarnMode = false
	ConfirmationWithOutLineWrap("testWarnWithOutLineWrap")
	WarnMode = true
	ConfirmationWithOutLineWrap("testWarnWithOutLineWrap")
}

func TestWritePrint(t *testing.T) {
	WritePrint(nil, "%s", "testNoteWrite")
	WritePrint(write, "%sNoteWrite", "test")
	assert.Equal(t, "testNoteWrite", write.String())
	write.Reset()
}

func TestNoteWrite(t *testing.T) {
	NoteWrite(write, "testNoteWrite")
	if !IsWindows() {
		assert.Equal(t, "testNoteWrite\n", write.String())
	}
	write.Reset()
}

func TestInfoWrite(t *testing.T) {
	InfoWrite(write, "testInfoWrite")
	if !IsWindows() {
		assert.Equal(t, "testInfoWrite\n", write.String())
	}
	write.Reset()
}

func TestGetMessageWithTwoParam(t *testing.T) {
	SetMessageByLang(LangEn)
	msg := GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, "default", "test")
	assert.Equal(t, "Profile default deleted. The default profile is test.", msg)
	SetMessageByLang(LangCn)
	msg = GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, "default", "test")
	assert.Equal(t, "删除配置项default成功,默认配置项为test", msg)
}

// TestWriteWarnMsgWithFormat_Success 测试 writeWarnMsgWithFormat 正常写入路径
func TestWriteWarnMsgWithFormat_Success(t *testing.T) {
	// 保存原始 warnOutput
	originalOutput := warnOutput
	defer func() { warnOutput = originalOutput }()

	// 设置 buffer 作为输出目标
	buf := &bytes.Buffer{}
	warnOutput = buf

	// 调用函数
	writeWarnMsgWithFormat("test message: %s", "value")

	// 验证输出
	assert.Equal(t, "test message: value", buf.String())
}

// TestWriteWarnMsgWithFormat_Error 测试 writeWarnMsgWithFormat 写入失败时的错误处理路径
func TestWriteWarnMsgWithFormat_Error(t *testing.T) {
	// 保存原始 warnOutput
	originalOutput := warnOutput
	defer func() { warnOutput = originalOutput }()

	// 使用不可写的 writer 触发错误
	warnOutput = &errorWriter{}

	// 验证不会 panic，且错误被正确记录到 CLIDebug
	// 由于 CLIDebug 在非 debug 模式下不输出，这里主要验证函数正常返回
	writeWarnMsgWithFormat("test")
}
