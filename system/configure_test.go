// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"bytes"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestDoConfigureCmd(t *testing.T) {
	util.RemovePath(common.ConfigPath)
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Write = write
	DoConfigureCmd(ctx)
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = common.InputParams{"cli-profile": &common.InputParam{Value: "test", HasParsed: true},
		config.CliAccessKey: &common.InputParam{Value: "testAK", HasParsed: true},
		config.CliSecretKey: &common.InputParam{Value: "testSK", HasParsed: true},
		"aa":                &common.InputParam{Value: "bb", HasParsed: true}}
	DoConfigureCmd(ctx)
	err := ctx.Command.SetCustomProfile(nil)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	delete(ctx.InputParams, "aa")
	ctx.Command.Operation = config.SetOperation
	DoConfigureCmd(ctx)
	err = ctx.Command.SetCustomProfile(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, ctx.Command.Conf.CustomProfile)
	ctx.Command.Conf.GetLocalConfiguration()
	assert.Nil(t, ctx.Command.Conf.GetErr)
	if ctx.Command.Conf.GetErr != nil {
		return
	}

	expectProfile := config.Profile{ProfileName: "test", AuthMode: common.AkSk, AccessKeyId: "testAK", SecretAccessKey: "testSK",
		CliSkipSecureVerify: util.FalseStr, ConnectTimeout: 5, ReadTimeout: 10}
	expectProfile.SetConfiguration(ctx.Command.Conf.Configuration)
	err = expectProfile.SetAkAndSk(
		[]byte(expectProfile.AccessKeyId), []byte(expectProfile.SecretAccessKey))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	expectProfile.SetConfiguration(nil)
	ctx.Command.Conf.CustomProfile.SetConfiguration(nil)
	assert.Equal(t, expectProfile, *(ctx.Command.Conf.CustomProfile))

	err = ctx.Command.SetCustomProfile(common.InputParams{config.CliProfile: &common.InputParam{Value: "test",
		IsCustom: false, IsEncrypt: false, HasParsed: true}})
	assert.Nil(t, err)
	if err == nil {
		ctx.Command.Conf.CustomProfile.SetConfiguration(nil)
		assert.Equal(t, expectProfile, *(ctx.Command.Conf.CustomProfile))
	}
	util.RemovePath(common.ConfigPath)
	ctx.Write.(*bytes.Buffer).Reset()
}

var DoConfigureCmdExpect = `
` + util.GetMessage(util.MSG_DESCRIPTION_TIPS) + `
  ` + util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIPS) + `

` + util.GetMessage(util.MSG_USAGE_TIPS) + `
  ` + util.CliShortName + ` configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]

` + util.GetMessage(util.MSG_PARAMS_TIPS) + `
  --cli-profile
    optional    string    ` + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS) + `
  --cli-custom
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(config.BoolValueList)) + `
  --cli-output
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(config.GetOutputFormatList())) + `
  --cli-query
    optional    string    ` + util.GetMessage(util.MSG_QUERY_USAGE_TIPS) + `
  --cli-output-num
    optional    string    ` + util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIPS) + `
`

func TestDoConfigureCmdHelp(t *testing.T) {
	ctx := model.NewContext()
	ctx.Write = write
	ctx.Command.Service = model.ConfigureOperate
	DoConfigureCmd(ctx)
	expect := util.GetMessage(util.MSG_CONFIG_HELP_TIPS) + "\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  " + util.CliShortName + " configure <operation> --param1=value1 ..."
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.SetHelp(true)
	DoConfigureCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Operation = "selp"
	ctx.Command.SetHelp(false)
	DoConfigureCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Operation = "show"
	ctx.Command.SetHelp(true)
	DoConfigureCmd(ctx)
	copyright := util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(time.Now().Year()) + " Huawei Technologies Co., Ltd."
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), copyright)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), DoConfigureCmdExpect)
	ctx.Write.(*bytes.Buffer).Reset()
}

func prepareConfigForTest() *model.Context {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = common.InputParams{config.CliProfile: &common.InputParam{Value: "test", HasParsed: true},
		config.CliXAuthToken: &common.InputParam{Value: "1", HasParsed: true}}
	util.RemovePath(common.ConfigPath)
	DoConfigureCmd(ctx)
	return ctx
}

func TestDoConfigureCmd_set(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Write = write
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = common.InputParams{config.CliProfile: &common.InputParam{Value: "test", HasParsed: true},
		config.CliXAuthToken: &common.InputParam{Value: "1", HasParsed: true}}
	util.RemovePath(common.ConfigPath)
	DoConfigureCmd(ctx)
	assert.Equal(t, "token", ctx.InputParams[config.CliMode].Value)
	delete(ctx.InputParams, config.CliMode)

	err := ctx.Command.SetCustomProfile(common.InputParams{config.CliProfile: &common.InputParam{Value: "test", HasParsed: true}})
	assert.Nil(t, err)
	expectProfile := config.Profile{
		ProfileName: "test", AuthMode: "token", XAuthToken: "1", ConnectTimeout: 5, ReadTimeout: 10, CliSkipSecureVerify: util.FalseStr}
	expectProfile.SetConfiguration(ctx.Command.Conf.Configuration)
	err = expectProfile.SetToken([]byte(expectProfile.XAuthToken))
	assert.Nil(t, err)
	expectProfile.SetConfiguration(nil)
	ctx.Command.Conf.CustomProfile.SetConfiguration(nil)
	profile := *(ctx.Command.Conf.CustomProfile)
	assert.Equal(t, expectProfile, profile)
	util.RemovePath(common.ConfigPath)
}

func TestDoConfigureCmd_show(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Write = write
	ctx.Write.(*bytes.Buffer).Reset()
	ctx.Command.Operation = config.ShowOperation
	ctx.InputParams = common.InputParams{config.CliProfile: &common.InputParam{Value: "test", HasParsed: true}}
	DoConfigureCmd(ctx)
	except := `{
  "name": "test",
  "mode": "token",
  "accessKeyId": "",
  "secretAccessKey": "",
  "securityToken": "",
  "xAuthToken": "****",
  "region": "",
  "projectId": "",
  "domainId": "",
  "skipSecureVerify": "false",
  "readTimeout": 10,
  "connectTimeout": 5,
  "retryCount": 0
}
`
	assert.Equal(t, except, ctx.Write.(*bytes.Buffer).String())
	write.Reset()
	util.RemovePath(common.ConfigPath)
}

func TestDoConfigureCmd_test(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = config.TestOperation
	ctx.InputParams = common.InputParams{}
	DoConfigureCmd(ctx)
	util.RemovePath(common.ConfigPath)
}

func TestDoConfigureCmd_delete(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = config.DeleteOperation
	ctx.InputParams = common.InputParams{config.CliProfile: &common.InputParam{Value: "test", HasParsed: true}}
	DoConfigureCmd(ctx)
	conf := &config.Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	assert.Equal(t, util.FalseStr, conf.Configuration.AgreePrivacy)
	assert.Equal(t, util.NullString, conf.Configuration.CurrentProfile)
	assert.Len(t, conf.Configuration.Profiles, 0)
}

func TestDoConfigureCmd_clear(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = config.ClearOperation
	ctx.InputParams = common.InputParams{}
	DoConfigureCmd(ctx)
}

func TestDoConfigureCmd_init(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = config.InitOperation
	ctx.InputParams = common.InputParams{}
	DoConfigureCmd(ctx)
}

func TestDoConfigureCmd_sso(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = config.SsoOperation
	ctx.InputParams = common.InputParams{}
	DoConfigureCmd(ctx)
}

func TestDoConfigureCmd_default(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = "invalidOperation"
	ctx.InputParams = common.InputParams{}
	DoConfigureCmd(ctx)
}

func TestDoConfigureCmd_list(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = config.ListOperation
	ctx.InputParams = common.InputParams{}
	ctx.Write = write
	DoConfigureCmd(ctx)
	assert.NotEmpty(t, write.String())
}
