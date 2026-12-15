// Package util
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
//go:build !windows
// +build !windows

package util

import (
	"io"
	"os"
	"strings"
	"syscall"

	"github.com/fatih/color"
)

var (
	Error        = color.New(errorAttribute...)        // Error color style
	Info         = color.New(infoAttribute...)         // Info color style
	Warn         = color.New(warnAttribute...)         // Warn color style
	Confirmation = color.New(confirmationAttribute...) // Confirmation color style
	Note         = color.New(noteAttribute...)         // Note color style
	Question     = color.New(questionAttribute...)     // Question color style
)

func init() {
	initMsg()
}

// GetFileLock 获取文件锁
func GetFileLock(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
}

// ReleaseFileLock 释放文件锁
func ReleaseFileLock(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
}

// GetOsLang 获取系统语言
func GetOsLang() string {
	for _, env := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		langEnv := os.Getenv(env)
		if langEnv == NullString {
			continue
		}
		// "LANGUAGE"取值格式为："en_AU.UTF-8:en_GB.UTF-8:en.UTF-8","sv:de"
		// "LANG", "LC_ALL", "LC_MESSAGES"取值格式为："en_US.UTF-8","zh_CN"
		if strings.HasPrefix(langEnv, "zh") {
			return LangCn
		}
		return LangEn
	}
	return LangEn
}

// 以Error style在非Windows系统打印信息
func errorln(a interface{}) {
	Error.Println(a)
}

// 以Info style在非Windows系统打印信息
func infoln(a ...interface{}) {
	Info.Println(a...)
}

// 以Info style在Windows系统打印信息,不换行
func infoWithOutLineWrap(a ...interface{}) {
	Info.Print(a...)
}

// 以Warn style在非Windows系统打印信息
func warnln(a ...interface{}) {
	writeWarnMsgWithFormat("%s", Warn.Sprintln(a...))
}

// 以特定格式在非Windows系统输出Warn信息
func warnPrintf(format string, a ...interface{}) {
	writeWarnMsgWithFormat("%s", Warn.Sprintf(format, a...))
}

// 以Warn style在非Windows系统打印信息,不换行
func warnWithOutLineWrap(a ...interface{}) {
	writeWarnMsgWithFormat("%s", Warn.Sprint(a...))
}

// 以Question style在非Windows系统打印信息,不换行
func questionWithOutLineWrap(a ...interface{}) {
	Question.Print(a...)
}

// 以Confirmation style在非Windows系统打印信息,不换行
func confirmationWithOutLineWrap(a ...interface{}) {
	Confirmation.Print(a...)
}

// 以Note style在非Windows系统打印信息
func noteln(a ...interface{}) {
	Note.Println(a...)
}

// 以Note style在非Windows系统打印信息,不换行
func noteWithOutLineWrap(write io.Writer, a ...interface{}) {
	WritePrint(write, "%s", Note.Sprint(a...))
}

// 以流的形式在非Windows系统打印Note信息
func noteWrite(write io.Writer, a ...interface{}) {
	WritePrint(write, "%s\n", Note.Sprint(a...))
}

// 以流的形式在非Windows系统打印Info信息
func infoWrite(write io.Writer, a ...interface{}) {
	WritePrint(write, "%s\n", Info.Sprint(a...))
}
