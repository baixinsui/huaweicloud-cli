// Package util
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
)

var (
	/*
		添加一种新的字体输出色彩的步骤：
		1. 定义对应的Attribute
		2.1. 在util_unix.go中定义对应的Style变量
		2.2. 在util_windows.go中定义对应的windows系统相应色彩的常量,并在initWinColorsMap方法中添加其对应关系(否则该色彩字体无法正常输出)
		3. 定义该色彩的输出方法,并在util_unix.go和util_windows.go定义此方法引用的实际输出方法
	*/
	errorAttribute        = []color.Attribute{color.Bold, color.FgHiRed}    // Error color style
	infoAttribute         = []color.Attribute{color.Bold, color.FgHiGreen}  // Info color style
	warnAttribute         = []color.Attribute{color.Bold, color.FgHiYellow} // Warn color style
	confirmationAttribute = []color.Attribute{color.Bold, color.FgHiYellow} // Confirmation color style
	noteAttribute         = []color.Attribute{color.Bold, color.FgHiCyan}   // Note color style
	questionAttribute     = []color.Attribute{color.Bold, color.FgHiWhite}  // Question color style
	// WarnMode 是否打印warning信息
	WarnMode = true
	// warnOutput 是 Warnln 等警告输出的写入目标，Windows 与非 Windows 公用。
	warnOutput io.Writer = os.Stdout
)

func initMsg() {
	agDictCN()
	agDictEN()
	apiExplorerDictCN()
	apiExplorerDictEN()
	autoCompleteDictCN()
	autoCompleteDictEN()
	configDictCN()
	configDictEN()
	customDictCN()
	customDictEN()
	envDictCN()
	envDictEN()
	fileReadAndWriteDictCN()
	fileReadAndWriteDictEN()
	logDictCN()
	logDictEN()
	metaDictCN()
	metaDictEN()
	openApiDictCN()
	openApiDictEN()
	otherDictCN()
	otherDictEN()
	outPutParamDictCN()
	outPutParamDictEN()
	paramDictCN()
	paramDictEN()
	requestDictCN()
	requestDictEN()
	constraintDictCN()
	constraintDictEN()
	secureDictCN()
	secureDictEN()
	skeletonDictCN()
	skeletonDictEN()
	ssoDictCN()
	ssoDictEN()
	templateDictCN()
	templateDictEN()
	updateDictCN()
	updateDictEN()
	usageDictCN()
	usageDictEN()
	waiterDictCN()
	waiterDictEN()
}

func GetMessage(msgCode string) string {
	if strings.EqualFold(MsgLang, LangCn) {
		return dictCN[msgCode]
	}
	return dictEN[msgCode]
}

func GetMessageWithOneParam(msgCode string, str string) string {
	return fmt.Sprintf(GetMessage(msgCode), str)
}

func GetMessageWithTwoParam(msgCode string, str1, str2 string) string {
	return fmt.Sprintf(GetMessage(msgCode), str1, str2)
}

func GetMessageWithThreeParam(msgCode string, str1, str2, str3 string) string {
	return fmt.Sprintf(GetMessage(msgCode), str1, str2, str3)
}

func GetMessageWithFourParam(msgCode string, str1, str2, str3, str4 string) string {
	return fmt.Sprintf(GetMessage(msgCode), str1, str2, str3, str4)
}

// Errorln 以 Error style 打印信息并记录非USER_ERROR类型错误到日志文件中
func Errorln(err interface{}) {
	// 打印前记录日志
	CliLogError(err)
	if cliError, ok := err.(CliErrorType); ok {
		err = fmt.Sprint(cliError.errTag, cliError.errMessage)
	}
	errorln(err)
}

// Infoln 以 Info style 打印信息
func Infoln(msg ...interface{}) {
	infoln(msg...)
}

// Warnln 以 Warn style 打印信息
func Warnln(msg ...interface{}) {
	if !IsWarn() {
		return
	}
	warnln(msg...)
}

// SetWarnOutput 把后续告警写到 w，并返回一个函数，调用它会写回原来的输出目标。
func SetWarnOutput(w io.Writer) func() {
	previous := warnOutput
	warnOutput = w
	return func() { warnOutput = previous }
}

// writeWarnMsgWithFormat 跨平台统一的 Warn 输出函数，写入 warnOutput 并记录错误
func writeWarnMsgWithFormat(format string, a ...interface{}) {
	if _, err := fmt.Fprintf(warnOutput, format, a...); err != nil {
		CLIDebug("failed to print the warning message: " + err.Error())
	}
}

// ConfirmationWithOutLineWrap 以 Confirmation style 打印信息,不换行
func ConfirmationWithOutLineWrap(msg ...interface{}) {
	confirmationWithOutLineWrap(msg...)
}

// WarnWithOutLineWrap 以 Warn style 打印信息,不换行
func WarnWithOutLineWrap(msg ...interface{}) {
	if !IsWarn() {
		return
	}
	warnWithOutLineWrap(msg...)
}

// QuestionWithOutLineWrap 以 Question style 打印信息
func QuestionWithOutLineWrap(msg ...interface{}) {
	questionWithOutLineWrap(msg...)
}

// InfoWithOutLineWrap 以 Info style 打印信息,不换行
func InfoWithOutLineWrap(msg ...interface{}) {
	infoWithOutLineWrap(msg...)
}

// WarnPrintf 以特定格式输出Warn信息
func WarnPrintf(format string, msg ...interface{}) {
	if !IsWarn() {
		return
	}
	warnPrintf(format, msg...)
}

// Noteln 以 Note style 打印信息
func Noteln(msg ...interface{}) {
	noteln(msg...)
}

// NoteWithOutLineWrap 以 Note style 打印信息,不换行
func NoteWithOutLineWrap(write io.Writer, msg ...interface{}) {
	noteWithOutLineWrap(write, msg...)
}

// WritePrint 根据write对象是否为空，输出参数内容
func WritePrint(write io.Writer, format string, outputStr ...interface{}) {
	if write == nil {
		fmt.Println(outputStr...)
	} else {
		fmt.Fprintf(write, format, outputStr...)
	}
}

// NoteWrite 以流的形式打印Note信息
func NoteWrite(write io.Writer, msg ...interface{}) {
	noteWrite(write, msg...)
}

// InfoWrite 以流的形式打印Info信息
func InfoWrite(write io.Writer, msg ...interface{}) {
	infoWrite(write, msg...)
}

// IsWarn 判断是否需要打印提示信息
func IsWarn() bool {
	return WarnMode
}
