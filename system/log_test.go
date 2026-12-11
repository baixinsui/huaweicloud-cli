// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"bytes"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"path/filepath"
	"testing"
)

func TestDoLogCmd(t *testing.T) {
	logConfigPath := filepath.Join(common.RootPath, util.CliLogConfigName)
	util.RemovePath(logConfigPath)
	ctx := model.NewContext()
	ctx.Write = write
	ctx.Command = nil
	DoLogCmd(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())

	ctx.Command = model.NewCommand()
	DoLogCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n"+util.SpaceStr+util.GetMessage(util.MSG_LOG_HELP_TIPS))
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.SetHelp(true)
	DoLogCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n"+util.SpaceStr+util.GetMessage(util.MSG_LOG_HELP_TIPS))
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.InputParams = common.InputParams{"test": &common.InputParam{Value: "test", HasParsed: true}}
	DoLogCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n"+util.SpaceStr+util.GetMessage(util.MSG_LOG_HELP_TIPS))
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Service = model.LogOperate
	ctx.Command.Operation = config.SetOperation
	ctx.Command.SetHelp(false)
	ctx.InputParams = common.InputParams{"level": &common.InputParam{Value: "info", HasParsed: true},
		"max-file-size":    &common.InputParam{Value: "5", HasParsed: true},
		"max-file-num":     &common.InputParam{Value: "3", HasParsed: true},
		"retention-period": &common.InputParam{Value: "30", HasParsed: true}}
	DoLogCmd(ctx)
	cliLogger, err := config.GetLogConfig()
	assert.Nil(t, err)
	assert.Equal(t, logrus.InfoLevel, cliLogger.LogLevel)
	assert.Equal(t, int64(5), cliLogger.MaxFileSize)
	assert.Equal(t, 3, cliLogger.MaxFileNum)
	assert.Equal(t, 30, cliLogger.LogRetentionPeriod)
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.InputParams = common.InputParams{"test": &common.InputParam{Value: "info", HasParsed: true}}
	DoLogCmd(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())

	ctx.InputParams = common.InputParams{}
	ctx.Command.Operation = config.ShowOperation
	DoLogCmd(ctx)
	expect := "{\n  \"maxFileSize\": 5,\n  \"maxFileNum\": 3,\n  \"logLevel\": \"info\",\n  \"logRetentionPeriod\": 30\n}\n"
	assert.Equal(t, expect, ctx.Write.(*bytes.Buffer).String())
	util.RemovePath(logConfigPath)
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestDoLogCmd_Help(t *testing.T) {
	ctx := model.NewContext()
	ctx.Write = write
	ctx.Command.Service = model.LogOperate
	ctx.Command.Operation = config.SetOperation
	ctx.Command.SetHelp(true)
	DoLogCmd(ctx)
	expect := "log set --level=info --param1=value1 ..."
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
	ctx.Write.(*bytes.Buffer).Reset()
}
