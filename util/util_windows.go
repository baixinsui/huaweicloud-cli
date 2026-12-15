// Package util
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
//go:build windows
// +build windows

package util

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/fatih/color"
	"golang.org/x/sys/windows"
)

const (
	winBgBlack     uint16 = 0x00                    // 0 黑色
	winFgGreen     uint16 = 0x02                    // 2 绿色
	winFgRed       uint16 = 0x04                    // 4 红色
	winFgYellow    uint16 = 0x06                    // 6 黄色
	winFgWhite     uint16 = 0x07                    // 7 白色
	winFgIntensity uint16 = 0x0008                  // 8 前景强度
	winFgLightAqua uint16 = 0x0b                    // 11 淡浅绿色
	winDefSetting         = winBgBlack | winFgWhite // 前景白色,背景黑色
	FullColorTpl          = "\x1b[%sm%s\x1b[0m"
	retryInterval         = 100 * time.Millisecond
)

var (
	output               = os.Stdout
	supportColor         = IsSupportColor()         // 判断当前终端是否天然支持色彩输出,不支持时启用VTP(Virtual Terminal Processing)以支持真彩色
	winInitAttribute     uint16                     // 控制台初始文字属性
	kernel32             *syscall.LazyDLL           // 加载相关的windows dll
	procSetTextAttribute *syscall.LazyProc          // 设置控制台文字属性
	winColorsMap         map[color.Attribute]uint16 // color.Attribute与Windows色彩的匹配关系
)

func init() {
	initMsg()
	if supportColor {
		return
	}
	// 终端不支持色彩输出时,需初始化Windows系统启用VTP以支持色彩输出需要的dll
	initWinColorsMap()
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	procSetTextAttribute = kernel32.NewProc("SetConsoleTextAttribute")
	winInitAttribute = getInitAttribute(output)
}

// GetFileLock 获取文件锁
func GetFileLock(file *os.File) error {
	dll, err := syscall.LoadLibrary("kernel32.dll")
	if err != nil {
		return errors.New("failed to load kernel32.dll")
	}
	defer syscall.FreeLibrary(dll)

	lockFileFunc, err := syscall.GetProcAddress(dll, "LockFile")
	if err != nil {
		return errors.New("file lock is not supported")
	}
	for {
		result, _, _ := syscall.Syscall6(lockFileFunc, 5, file.Fd(), 0, 0, 0, 1, 0)
		if int(result) != 0 {
			// get lock
			break
		}
		time.Sleep(retryInterval)
	}
	return nil
}

// ReleaseFileLock 释放文件锁
func ReleaseFileLock(file *os.File) error {
	dll, err := syscall.LoadLibrary("kernel32.dll")
	if err != nil {
		return errors.New("failed to load kernel32.dll")
	}
	defer syscall.FreeLibrary(dll)
	unlockFileFunc, err := syscall.GetProcAddress(dll, "UnlockFile")
	if err != nil {
		return errors.New("file lock is not supported")
	}
	result, _, _ := syscall.Syscall6(unlockFileFunc, 5, file.Fd(), 0, 0, 0, 1, 0)
	if int(result) == 0 {
		return errors.New("failed to unlock metadata file")
	}
	return nil
}

// GetOsLang 获取系统语言
func GetOsLang() string {
	dllKernel := syscall.NewLazyDLL("Kernel32.dll")
	proc := dllKernel.NewProc("GetUserDefaultUILanguage")
	langId, _, _ := proc.Call()
	// 此处忽略返回的error，因为可能会返回windows.ERROR_SUCCESS (0)错误，实际成功
	// 2052：此LangId在Windows系统中标识简体中文
	if langId == 2052 {
		return LangCn
	}
	return LangEn
}

// 初始化color.Attribute与Windows色彩匹配的map
func initWinColorsMap() {
	winColorsMap = map[color.Attribute]uint16{
		color.Bold:       winFgIntensity,
		color.FgHiRed:    winFgRed,
		color.FgHiGreen:  winFgGreen,
		color.FgHiYellow: winFgYellow,
		color.FgHiCyan:   winFgLightAqua,
		color.FgHiWhite:  winFgWhite,
	}
}

func IsSupportColor() bool {
	envTerm := os.Getenv("TERM")
	// xterm终端(如:git bash)通常支持颜色
	if strings.Contains(envTerm, "xterm") {
		return true
	}
	// 判断是否是特殊色彩终端:Alacritty终端模拟器支持24bit颜色;若TERM的取值是screen-256color,tmux-256color,rxvt-unicode-256color,则支持256色彩
	if envTerm == "alacritty" || envTerm == "screen-256color" || envTerm == "tmux-256color" || envTerm == "rxvt-unicode-256color" {
		return true
	}
	// 判断是否是ConEmu software,例如:ConEmuANSI=ON或ANSICON=189x2000 (189x43)
	if os.Getenv("ConEmuANSI") == "ON" || os.Getenv("ANSICON") != NullString {
		return true
	}
	// 如果支持true-color,则也支持256-color
	return strings.Contains(os.Getenv("COLORTERM"), "truecolor")
}

// 设置输出时的文字属性
func colorsToWinAttr(colors []color.Attribute) uint16 {
	var setting uint16
	for _, c := range colors {
		if wc, ok := winColorsMap[c]; ok {
			setting |= wc
		}
	}
	return setting
}

// 按已有属性输出文字
func winInternalPrint(w io.Writer, str string, attribute uint16, newline bool) {
	if setConsoleTextAttr(attribute) == nil {
		defer setConsoleTextAttr(winInitAttribute)
	}
	if newline {
		_, _ = fmt.Fprintln(w, str)
	} else {
		_, _ = fmt.Fprint(w, str)
	}
}

// 设置控制台文字属性
func setConsoleTextAttr(winAttr uint16) error {
	_, _, err := procSetTextAttribute.Call(uintptr(syscall.Stdout), uintptr(winAttr))
	// 如果成功,err.Error()为"The operation completed successfully."此时将err置空
	if err != nil && err.Error() == "The operation completed successfully." {
		err = nil
	}
	return err
}

// 格式化println方法的入参
func formatArgsForPrintln(args ...interface{}) string {
	if ln := len(args); ln == 0 {
		return NullString
	} else if ln == 1 {
		return fmt.Sprint(args[0])
	} else {
		message := fmt.Sprintln(args...)
		// 删除句末的换行符
		return message[:len(message)-1]
	}
}

func doPrintln(w io.Writer, colors []color.Attribute, args ...interface{}) {
	str := formatArgsForPrintln(args...)
	if supportColor {
		_, _ = fmt.Fprintln(w, renderString(colors2code(colors), str))
	} else {
		winPrintln(w, str, colors...)
	}
}

func doPrint(w io.Writer, colors []color.Attribute, args ...interface{}) {
	str := fmt.Sprint(args...)
	if supportColor {
		_, _ = fmt.Fprint(w, renderString(colors2code(colors), str))
	} else {
		winPrint(w, str, colors...)
	}
}

func doPrintf(w io.Writer, colors []color.Attribute, format string, args ...interface{}) {
	str := fmt.Sprintf(format, args...)
	if supportColor {
		_, _ = fmt.Fprint(w, renderString(colors2code(colors), str))
	} else {
		winPrint(w, str, colors...)
	}
}

// 在Windows环境执行带色彩输出的Println方法
func winPrintln(w io.Writer, str string, colors ...color.Attribute) {
	winInternalPrint(w, str, colorsToWinAttr(colors), true)
}

// 在Windows环境执行带色彩输出的print方法
func winPrint(w io.Writer, str string, colors ...color.Attribute) {
	winInternalPrint(w, str, colorsToWinAttr(colors), false)
}

// 根据格式code渲染字符串str
func renderString(code string, str string) string {
	if len(code) == 0 || str == NullString || !supportColor {
		return str
	}
	return fmt.Sprintf(FullColorTpl, code, str)
}

// 将色彩属性转为字符串,返回值格式为"32;45;3"
func colors2code(colors []color.Attribute) string {
	if len(colors) == 0 {
		return NullString
	}
	var codes []string
	for _, c := range colors {
		codes = append(codes, fmt.Sprintf("%d", c))
	}
	return strings.Join(codes, Semicolon)
}

// 获取初始时的文字文字属性
func getInitAttribute(file *os.File) uint16 {
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(windows.Handle(file.Fd()), &info); err != nil {
		return winDefSetting
	}
	return info.Attributes
}

// 以Error style在Windows系统打印信息
func errorln(a interface{}) {
	doPrintln(output, errorAttribute, a)
}

// 以Info style在Windows系统打印信息
func infoln(a ...interface{}) {
	doPrintln(output, infoAttribute, a...)
}

// 以Info style在Windows系统打印信息,不换行
func infoWithOutLineWrap(a ...interface{}) {
	doPrint(output, infoAttribute, a...)
}

// 以Warn style在Windows系统打印信息
func warnln(a ...interface{}) {
	doPrintln(warnOutput, warnAttribute, a...)
}

// 以特定格式在Windows系统输出Warn信息
func warnPrintf(format string, a ...interface{}) {
	doPrintf(warnOutput, warnAttribute, format, a...)
}

// 以Warn style在Windows系统打印信息,不换行
func warnWithOutLineWrap(a ...interface{}) {
	doPrint(warnOutput, warnAttribute, a...)
}

// 以Question style在Windows系统打印信息,不换行
func questionWithOutLineWrap(a ...interface{}) {
	doPrint(output, questionAttribute, a...)
}

// 以Confirmation style在Windows系统打印信息,不换行
func confirmationWithOutLineWrap(a ...interface{}) {
	doPrint(output, confirmationAttribute, a...)
}

// 以Note style在Windows系统打印信息
func noteln(a ...interface{}) {
	doPrintln(output, noteAttribute, a...)
}

// 以Note style在Windows系统打印信息,不换行
func noteWithOutLineWrap(_ io.Writer, a ...interface{}) {
	doPrint(output, noteAttribute, a...)
}

// 以流的形式在Windows系统打印Note信息
func noteWrite(_ io.Writer, a ...interface{}) {
	noteln(a...)
}

// 以流的形式在Windows系统打印Info信息
func infoWrite(_ io.Writer, a ...interface{}) {
	infoln(a...)
}
