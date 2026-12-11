// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func TestShowVersion(t *testing.T) {
	copyright := "\n" + util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(time.Now().Year()) + " Huawei Technologies Co., Ltd."
	expect := "\n\n" + util.GetMessage(util.MSG_DESCRIPTION_TIPS) + "\n  " + util.GetMessage(util.MSG_VERSION_USAGE_TIPS) + "\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  " + util.CliShortName + " version\n"
	params := []common.InputParams{{util.ParamPrefix + util.Help: &common.InputParam{Value: util.NullString, HasParsed: true}},
		{"XXX": &common.InputParam{Value: util.NullString, HasParsed: true}}}
	ctx := model.NewContext()
	ctx.Command.Service = model.VersionOperate
	ctx.Command.Operation = "XXX"
	ctx.Write = write
	ShowVersion(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), copyright)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Operation = util.NullString
	for _, param := range params {
		ctx.InputParams = param
		ShowVersion(ctx)
		assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), copyright)
		assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
		ctx.Write.(*bytes.Buffer).Reset()
	}

	ctx.InputParams = common.InputParams{}
	ShowVersion(ctx)
	if !util.IsWindows() {
		assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_THE_CURRENT_VERSION_TIPS, util.CliFullName,
			util.CliVersion+"\n"), ctx.Write.(*bytes.Buffer).String())
	}
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command = nil
	ShowVersion(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())
}

func TestVersionCmdParamValid(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Service = "version"
	ctx.Command.Operation = "test"
	ctx.Write = write
	ctx.InputParams = common.InputParams{}
	isRight := versionCmdParamValid(ctx)
	assert.False(t, isRight)

	ctx.Command.Operation = util.NullString
	isRight = versionCmdParamValid(ctx)
	assert.True(t, isRight)

	ctx.InputParams = common.InputParams{"a": &common.InputParam{Value: "test", HasParsed: true}}
	isRight = versionCmdParamValid(ctx)
	assert.False(t, isRight)
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestVersionCmdParamValid_Help(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Service = "version"
	ctx.Command.Operation = "test"
	ctx.Command.SetHelp(true)
	ctx.Write = write
	ctx.InputParams = common.InputParams{}
	isRight := versionCmdParamValid(ctx)
	assert.False(t, isRight)
}

func TestVersionOperationHelp(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Service = model.VersionOperate
	ctx.Write = write
	versionOperationHelp(ctx.Write)
	copyright := "\n" + util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(time.Now().Year()) + " Huawei Technologies Co., Ltd."
	expect := "\n\n" + util.GetMessage(util.MSG_DESCRIPTION_TIPS) + "\n  " + util.GetMessage(util.MSG_VERSION_USAGE_TIPS) + "\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  " +
		util.CliShortName + " version\n"
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), copyright)
	ctx.Write.(*bytes.Buffer).Reset()
}
