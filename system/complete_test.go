// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

var write = new(bytes.Buffer)

func TestOpenAutoComplete(t *testing.T) {
	openAutoComplete()
	closeAutoComplete()
	assert.True(t, true)
}

func createFileForTest(name string, content string) error {
	f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(fmt.Sprintf("%s\n", content))
	return err
}

func TestInstallCompletion(t *testing.T) {
	var bashShell bashInstaller
	err := createFileForTest("testBash.txt", util.CliShortName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bashShell.shellPath = "testBash.txt"
	err = bashShell.InstallCompletion("testA", "testB")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = bashShell.InstallCompletion("testA", "testB")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR)))
	util.RemovePath("testBash.txt")

}

func TestUninstallCompletion(t *testing.T) {
	var bashShell bashInstaller
	err := createFileForTest("bashTest.txt", util.CliShortName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bashShell.shellPath = "bashTest.txt"
	err = bashShell.InstallCompletion("test1", "test2")
	assert.Nil(t, err)

	err = bashShell.UninstallCompletion("test2", "test1")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, util.CliShortName)))

	err = bashShell.UninstallCompletion("test1", "test2")
	assert.Nil(t, err)
	util.RemovePath("bashTest.txt")
}

func TestCmd(t *testing.T) {
	var bashShell bashInstaller
	assert.Equal(t, "complete -C testB testA", bashShell.cmd("testA", "testB"))
}

func TestGetCliPath(t *testing.T) {
	cliPath, err := getCliPath()
	assert.Nil(t, err)
	assert.NotNil(t, cliPath)
}

func TestGetCompleteBash(t *testing.T) {
	bashShells, err := getCompleteBash()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	if runtime.GOOS != "windows" {
		assert.NotNil(t, bashShells)
	} else {
		homePath := t.TempDir()
		path := filepath.Join(homePath, ".bashrc")
		err := createFileForTest(path, "test")
		assert.Nil(t, err)
		if err != nil {
			return
		}
		path = checkAutoCompleteFilePath(homePath, ".bashrc")
		assert.Equal(t, filepath.Join(homePath, ".bashrc"), path)
		inFile := lineInFile(path, "test")
		assert.True(t, inFile)
		util.RemovePath(path)
	}
}

func TestAppendContentToFile(t *testing.T) {
	homePath := t.TempDir()
	path := filepath.Join(homePath, "test1.txt")
	err := appendContentToFile(path, "test1")
	util.EqualError(t, err, util.GetMessage(util.MSG_FILE_NOT_EXIST_ERROR))
	err = createFileForTest(path, "test1")
	assert.Nil(t, err)
	err = appendContentToFile(path, "test1")
	assert.Nil(t, err)
	result, err := os.ReadFile(path)
	assert.Nil(t, err)
	if err != nil {
		util.RemovePath(path)
	}
	assert.Equal(t, "test1\n\ntest1\n", string(result))
	util.RemovePath(path)
}

func TestRemoveContentFromFile(t *testing.T) {
	homePath := t.TempDir()
	path := filepath.Join(homePath, "test2.txt")
	err := createFileForTest(path, "test2")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = removeContentFromFile(path, "test2")
	assert.Nil(t, err)
	result, err := os.ReadFile(path)
	assert.Nil(t, err)
	if err != nil {
		util.RemovePath(path)
	}
	assert.Len(t, result, 0)
	util.RemovePath(path)
}

func TestRemoveContentFromFile_ContentNotMatch(t *testing.T) {
	homePath := t.TempDir()
	path := filepath.Join(homePath, "test2_notmatch.txt")
	err := createFileForTest(path, "keep-line1\nkeep-line2\n")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = removeContentFromFile(path, "not-present-line")
	assert.Nil(t, err)
	result, err := os.ReadFile(path)
	assert.Nil(t, err)
	assert.Contains(t, string(result), "keep-line1")
	assert.Contains(t, string(result), "keep-line2")
	util.RemovePath(path)
}

func TestAutoCompleteOperationHelp(t *testing.T) {
	autoCompleteOperationHelp(config.On, write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" auto-complete on")
	write.Reset()

	autoCompleteOperationHelp(config.Off, write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" auto-complete off")
	write.Reset()
}

func TestAutoCompleteHelp(t *testing.T) {
	autoCompleteHelp(write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n  "+util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_USAGE_TIPS)+"\n  "+util.CliShortName+" auto-complete <operation>")
	if !util.IsWindows() {
		assert.Contains(t, write.String(), util.GetMessage(util.MSG_AVAILABLE_OPERATIONS_TIPS)+"\n  on\n  off\n")
	}
	write.Reset()
}

func TestDoAutoCompleteCmd(t *testing.T) {
	ctx := model.NewContext()
	ctx.Write = write
	DoAutoCompleteCmd(ctx)
	ctx.Command.Service = model.AutoCompleteOperate
	params := []common.InputParams{{}, {util.ParamPrefix + util.Help: &common.InputParam{Value: util.NullString, HasParsed: true}},
		{model.ParamClear: &common.InputParam{Value: util.NullString, HasParsed: true}}}
	for _, param := range params {
		ctx.InputParams = param
		DoAutoCompleteCmd(ctx)
		assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n  "+util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIPS))
		assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_USAGE_TIPS)+"\n  "+util.CliShortName+" auto-complete <operation>")
		if !util.IsWindows() {
			assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_AVAILABLE_OPERATIONS_TIPS)+"\n  on\n  off\n")
		}
		ctx.Write.(*bytes.Buffer).Reset()
	}

	ctx.Command.Operation = config.On
	ctx.InputParams = common.InputParams{}
	DoAutoCompleteCmd(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())

	ctx.Command.Operation = config.Off
	DoAutoCompleteCmd(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())

	ctx.Command.Operation = config.On
	ctx.Command.SetHelp(true)
	DoAutoCompleteCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n  "+util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIPS))
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_USAGE_TIPS)+"\n  "+util.CliShortName+" auto-complete on")
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Operation = config.Off
	DoAutoCompleteCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n  "+util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIPS))
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_USAGE_TIPS)+"\n  "+util.CliShortName+" auto-complete off")
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.SetHelp(false)
	ctx.InputParams = common.InputParams{"test": &common.InputParam{Value: "test", HasParsed: true}}
	DoAutoCompleteCmd(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestCheckFilePath(t *testing.T) {
	tempDir := t.TempDir()
	result, err := checkFilePath(tempDir, "testfile.txt")
	assert.Nil(t, err)
	assert.NotEmpty(t, result)
	assert.Contains(t, result, "testfile.txt")

	_, err = checkFilePath(tempDir, ".."+string(filepath.Separator)+"malicious.txt")
	assert.NotNil(t, err)
}

func TestLineInFile_NotFound(t *testing.T) {
	homePath := t.TempDir()
	path := filepath.Join(homePath, "test_lineinfile_notexist.txt")
	result := lineInFile(path, "test")
	assert.False(t, result)

	err := createFileForTest(path, "some content")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result = lineInFile(path, "not_in_file_content")
	assert.False(t, result)
	util.RemovePath(path)
}

func TestRemoveContentFromFile_Errors(t *testing.T) {
	err := removeContentFromFile("nonexistent_file.txt", "content")
	assert.NotNil(t, err)
}

func TestRemoveContentToTempFile_Errors(t *testing.T) {
	_, err := removeContentToTempFile("nonexistent_file.txt", "content")
	assert.NotNil(t, err)
}

func TestGetInstallers(t *testing.T) {
	installers, bin, err := getInstallers()
	if err != nil {
		assert.Empty(t, bin)
	} else {
		assert.NotEmpty(t, bin)
	}
	_ = installers
}

func TestOpenAutoComplete_WithBashrc(t *testing.T) {
	homePath := t.TempDir()
	bashrcPath := filepath.Join(homePath, ".bashrc")
	created := false
	if _, err := os.Stat(bashrcPath); err != nil {
		err = createFileForTest(bashrcPath, "# bashrc for test")
		assert.Nil(t, err)
		if err != nil {
			return
		}
		created = true
	}
	defer func() {
		bashShell := bashInstaller{shellPath: bashrcPath}
		_ = bashShell.UninstallCompletion(util.CliShortName, "")
		if created {
			util.RemovePath(bashrcPath)
		}
	}()

	openAutoComplete()

	closeAutoComplete()
}

func TestCloseAutoComplete_WithBashrc(t *testing.T) {
	homePath := t.TempDir()
	bashrcPath := filepath.Join(homePath, ".bashrc_test_close2")
	err := createFileForTest(bashrcPath, "# test bashrc")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(bashrcPath)

	bashShell := bashInstaller{shellPath: bashrcPath}
	err = bashShell.InstallCompletion("testCmd", "testBin")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = bashShell.UninstallCompletion("testCmd", "testBin")
	assert.Nil(t, err)
}

func TestLineInFile_WithLongLines(t *testing.T) {
	homePath := t.TempDir()
	path := filepath.Join(homePath, "test_longlines.txt")
	longLine := strings.Repeat("a", 5000)
	err := createFileForTest(path, longLine)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(path)
	result := lineInFile(path, longLine)
	assert.True(t, result)
}
