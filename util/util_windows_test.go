// Copyright (c) 2026 Huawei Technologies Co., Ltd.
//go:build windows
// +build windows

package util

import (
	"bytes"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
)

var isGitBash = strings.Contains(os.Getenv("TERM"), "xterm")

func TestGetOsLang(t *testing.T) {
	dllKernel := syscall.NewLazyDLL("Kernel32.dll")
	proc := dllKernel.NewProc("GetUserDefaultUILanguage")
	langId, _, _ := proc.Call()
	if langId != 2052 {
		assert.Equal(t, LangEn, GetOsLang())
	} else {
		assert.Equal(t, LangCn, GetOsLang())
	}
}

func TestInitWinColorsMap(t *testing.T) {
	initWinColorsMap()
	assert.Len(t, winColorsMap, 6)
}

func TestIsSupportColor_Base(t *testing.T) {
	if isGitBash {
		assert.True(t, IsSupportColor())
	} else {
		assert.False(t, IsSupportColor())
	}
}

func TestIsSupportColor_Term(t *testing.T) {
	termEnv := os.Getenv("TERM")
	err := os.Setenv("TERM", "xterm")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, IsSupportColor())

	err = os.Setenv("TERM", "tmux-256color")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, IsSupportColor())
	if termEnv == NullString {
		err = os.Unsetenv("TERM")
	} else {
		err = os.Setenv("TERM", termEnv)
	}
	assert.Nil(t, err)
}

func TestIsSupportColor_ConEmu(t *testing.T) {
	conEmuEnv := os.Getenv("ConEmuANSI")
	err := os.Setenv("ConEmuANSI", "ON")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, IsSupportColor())
	if conEmuEnv == NullString {
		err = os.Unsetenv("ConEmuANSI")
	} else {
		err = os.Setenv("ConEmuANSI", conEmuEnv)
	}
	assert.Nil(t, err)
}

func TestDoPrintln(t *testing.T) {
	supportColor = false
	if isGitBash {
		kernel32 = syscall.NewLazyDLL("kernel32.dll")
		procSetTextAttribute = kernel32.NewProc("SetConsoleTextAttribute")
	}
	doPrintln(output, errorAttribute, "test")
	supportColor = true
	doPrintln(output, errorAttribute, "test")
	supportColor = IsSupportColor()
}

func TestDoPrint(t *testing.T) {
	supportColor = false
	if isGitBash {
		kernel32 = syscall.NewLazyDLL("kernel32.dll")
		procSetTextAttribute = kernel32.NewProc("SetConsoleTextAttribute")
	}
	doPrint(output, errorAttribute, "test")
	supportColor = true
	doPrint(output, errorAttribute, "test")
	supportColor = IsSupportColor()
}

func TestDoPrintf(t *testing.T) {
	supportColor = false
	if isGitBash {
		kernel32 = syscall.NewLazyDLL("kernel32.dll")
		procSetTextAttribute = kernel32.NewProc("SetConsoleTextAttribute")
	}
	doPrintf(output, errorAttribute, "test")
	supportColor = true
	doPrintf(output, errorAttribute, "test")
	supportColor = IsSupportColor()
}

func TestColors2code(t *testing.T) {
	assert.Equal(t, "1;91", colors2code(errorAttribute))
	assert.Equal(t, NullString, colors2code([]color.Attribute{}))
}

func TestFormatArgsForPrintln(t *testing.T) {
	assert.Equal(t, NullString, formatArgsForPrintln(NullString))
	assert.Equal(t, "test", formatArgsForPrintln("test"))
	assert.Equal(t, "testA testB", formatArgsForPrintln("testA", "testB"))
	assert.Equal(t, "testA testB testC", formatArgsForPrintln("testA", "testB", "testC"))
}

func TestWinPrint(t *testing.T) {
	winPrint(output, "test", errorAttribute...)
}

func TestWinPrintln(t *testing.T) {
	winPrintln(output, "test", errorAttribute...)
}

func TestColorsToWinAttr(t *testing.T) {
	if isGitBash {
		initWinColorsMap()
	}
	assert.Equal(t, uint16(0xc), colorsToWinAttr(errorAttribute))
	assert.Equal(t, uint16(0x0), colorsToWinAttr([]color.Attribute{color.FgHiBlue}))
}

func TestRenderString(t *testing.T) {
	supportColor = false
	assert.Equal(t, "test", renderString(colors2code(errorAttribute), "test"))
	supportColor = true
	assert.Equal(t, "\x1b[1;91mtest\x1b[0m", renderString(colors2code(errorAttribute), "test"))
	supportColor = IsSupportColor()
}

func TestWinInternalPrint(t *testing.T) {
	winInternalPrint(output, "test", colorsToWinAttr(errorAttribute), false)
}

func TestSetConsoleTextAttr(t *testing.T) {
	EqualError(t, setConsoleTextAttr(winDefSetting), "The handle is invalid.")
}

func TestGetInitAttribute(t *testing.T) {
	assert.Equal(t, winDefSetting, getInitAttribute(output))
}

func TestErrorln_Win(t *testing.T) {
	errorln("test")
}

func TestInfoln_Win(t *testing.T) {
	infoln("test")
}

func TestInfoWithOutLineWrap_Win(t *testing.T) {
	infoWithOutLineWrap("test")
}

func TestWarnln_Win_SupportColor(t *testing.T) {
	originalSupportColor := supportColor
	// Test with supportColor = true
	supportColor = true
	buf := &bytes.Buffer{}
	restore := SetWarnOutput(buf)
	defer func() {
		supportColor = originalSupportColor
		restore()
	}()

	warnln("test with color")
	output := buf.String()
	assert.Contains(t, output, "test with color")
	assert.Contains(t, output, "\x1b[") // ANSI escape code

	// Test with supportColor = false
	if isGitBash {
		kernel32 = syscall.NewLazyDLL("kernel32.dll")
		procSetTextAttribute = kernel32.NewProc("SetConsoleTextAttribute")
	}
	supportColor = false
	buf.Reset()
	warnln("test without color")
	output = buf.String()
	assert.Contains(t, output, "test without color")
	assert.NotContains(t, output, "\x1b[") // No ANSI escape code
}

func TestWarnPrintf_Win_SupportColor(t *testing.T) {
	originalSupportColor := supportColor
	// Test with supportColor = true
	supportColor = true
	buf := &bytes.Buffer{}
	restore := SetWarnOutput(buf)
	defer func() {
		supportColor = originalSupportColor
		restore()
	}()
	warnPrintf("value: %s", "test")
	output := buf.String()
	assert.Contains(t, output, "value: test")
	assert.Contains(t, output, "\x1b[") // ANSI escape code

	// Test with supportColor = false
	if isGitBash {
		kernel32 = syscall.NewLazyDLL("kernel32.dll")
		procSetTextAttribute = kernel32.NewProc("SetConsoleTextAttribute")
	}
	supportColor = false
	buf.Reset()
	warnPrintf("value: %s", "test")
	output = buf.String()
	assert.Contains(t, output, "value: test")
	assert.NotContains(t, output, "\x1b[") // No ANSI escape code
}

func TestWarnWithOutLineWrap_Win_SupportColor(t *testing.T) {
	originalSupportColor := supportColor
	// Test with supportColor = true
	supportColor = true
	buf := &bytes.Buffer{}
	restore := SetWarnOutput(buf)
	defer func() {
		supportColor = originalSupportColor
		restore()
	}()
	warnWithOutLineWrap("nowrap test")
	output := buf.String()
	assert.Contains(t, output, "nowrap test")
	assert.Contains(t, output, "\x1b[") // ANSI escape code

	// Test with supportColor = false
	if isGitBash {
		kernel32 = syscall.NewLazyDLL("kernel32.dll")
		procSetTextAttribute = kernel32.NewProc("SetConsoleTextAttribute")
	}
	supportColor = false
	buf.Reset()
	warnWithOutLineWrap("nowrap test")
	output = buf.String()
	assert.Contains(t, output, "nowrap test")
	assert.NotContains(t, output, "\x1b[") // No ANSI escape code
}

func TestWarnln_Win(t *testing.T) {
	warnln("test")
}

func TestWarnPrintf_Win(t *testing.T) {
	warnPrintf("%s...\n", "test")
}

func TestWarnWithOutLineWrap_Win(t *testing.T) {
	warnWithOutLineWrap("test")
}

func TestQuestionWithOutLineWrap_Win(t *testing.T) {
	questionWithOutLineWrap("test")
}

func TestConfirmationWithOutLineWrap_Win(t *testing.T) {
	confirmationWithOutLineWrap("test")
}

func TestNoteln_Win(t *testing.T) {
	noteln("test")
}

func TestNoteWithOutLineWrap_Win(t *testing.T) {
	noteWithOutLineWrap(write, "test")
}

func TestNoteWrite_Win(t *testing.T) {
	noteWrite(write, "test")
}

func TestInfoWrite_Win(t *testing.T) {
	infoWrite(write, "test")
}
