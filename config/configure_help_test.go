// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/util"
)

func TestGetShowModeList_Cn(t *testing.T) {
	modeList := GetShowModeList()
	assert.Len(t, modeList, 4)
	assert.Contains(t, modeList, "AssumeRole")
	assert.Contains(t, modeList, "SSO")
	assert.Contains(t, modeList, "AKSK")
	assert.Contains(t, modeList, "ecsAgency")
}

func TestGetCheckModeList_Cn(t *testing.T) {
	modeList := GetCheckModeList()
	assert.Len(t, modeList, 6)
	assert.Contains(t, modeList, "AssumeRole")
	assert.Contains(t, modeList, "SSO")
	assert.Contains(t, modeList, "AKSK")
	assert.Contains(t, modeList, "ecsAgency")
	assert.Contains(t, modeList, "token")
	assert.Contains(t, modeList, "agency")
}

func TestGetCheckModeList_Intl(t *testing.T) {
	modeList := GetCheckModeList()
	assert.Len(t, modeList, 6)
	assert.Contains(t, modeList, "AssumeRole")
	assert.Contains(t, modeList, "SSO")
	assert.Contains(t, modeList, "AKSK")
	assert.Contains(t, modeList, "ecsAgency")
	assert.Contains(t, modeList, "token")
	assert.Contains(t, modeList, "agency")
}

func TestFormatPrintOperationHelp(t *testing.T) {
	FormatPrintOperationHelp(write, util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS), "test", []string{})
	expect := "\n" + util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(util.OnLineYear) + " Huawei Technologies Co., Ltd.\n\n" + util.GetMessage(util.MSG_DESCRIPTION_TIPS) + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS) + "\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  test\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestConfigureInitHelp(t *testing.T) {
	configureInitHelp(write)
	expect := "\n" + util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(util.OnLineYear) + " Huawei Technologies Co., Ltd.\n\n" + util.GetMessage(util.MSG_DESCRIPTION_TIPS) + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS) + "\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  " + util.CliShortName + " configure init\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

var setCmdPartialParams = util.ParamPrefix + CliSecurityToken + `
    optional    string    ` + util.GetMessage(util.MSG_SECURITY_TOKEN_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliLang + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIPS, util.BracketJoined(GetLangList())) + `
  ` + util.ParamPrefix + CliProjectId + `
    optional    string    ` + util.GetMessage(util.MSG_PROJECTID_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliDomainId + `
    optional    string    ` + util.GetMessage(util.MSG_DOMAINID_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliCustom + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  ` + util.ParamPrefix + CliReadTimeout + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultReadTimeout)) + `
  ` + util.ParamPrefix + CliConnectTimeout + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultConnectTimeout)) + `
  ` + util.ParamPrefix + CliRetryCount + `
    optional    int       ` + util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIPS, strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount), strconv.Itoa(minRetryCount)) + `
  ` + util.ParamPrefix + CliSkipSecureVerify + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(BoolValueList))

var akSkParams = `
  ` + util.ParamPrefix + CliRegion + `
    optional    string    ` + util.GetMessage(util.MSG_REGION_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliAccessKey + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_ACCESSKEY_USAGE_TIPS, util.CliShortName) + `
  ` + util.ParamPrefix + CliSecretKey + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_SECRETKEY_USAGE_TIPS, util.CliShortName) + `
  `

func TestConfigureSetHelp(t *testing.T) {
	configureSetHelp(write)
	setHelpMessage := `
` + util.GetMessage(util.MSG_PARAMS_TIPS) + `
  ` + util.ParamPrefix + CliProfile + `
    optional    string    ` + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliMode + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_MODE_USAGE_TIPS, util.BracketJoined(GetShowModeList())) + akSkParams + util.ParamPrefix + CliXAuthToken + `
    optional    string    ` + util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS) + `
  ` + setCmdPartialParams + `
  ` + util.ParamPrefix + CliAgDomainName + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_DOMAIN_NAME_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliAgDomainId + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_DOMAIN_ID_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliAgName + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliSourceProfile + `
    optional    string    ` + util.GetMessage(util.MSG_SOURCE_PROFILE_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliWarning + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  ` + util.ParamPrefix + CliAgreePrivacyStatement + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
`
	assert.Contains(t, write.String(), util.CliShortName+" configure set --cli-profile=profileName --param1=value1 ...")
	assert.Contains(t, write.String(), setHelpMessage)
	write.Reset()
}

func TestAddPrivacyParam(t *testing.T) {
	var configParam []string
	hcloudConfigParam := addPrivacyParam(configParam)
	assert.Contains(t, hcloudConfigParam, CliAgreePrivacyStatement)
}

func TestAddSsoParam(t *testing.T) {
	var configParam []string
	hcloudConfigParam := AddSsoParam(configParam)
	assert.Contains(t, hcloudConfigParam, CliSsoStartUrl)
}

func TestConfigureListHelp(t *testing.T) {
	configureListHelp(write)
	expect := `
` + util.GetMessage(util.MSG_PARAMS_TIPS) + `
  --cli-custom
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  --cli-output
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(GetOutputFormatList())) + `
  --cli-query
    optional    string    ` + util.GetMessage(util.MSG_QUERY_USAGE_TIPS) + `
  --cli-output-num
    optional    string    ` + util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIPS) + `
`
	assert.Contains(t, write.String(), util.CliShortName+" configure list [--cli-output=table --cli-query=profiles]")
	assert.Contains(t, write.String(), expect)
	write.Reset()
}

func TestConfigureShowHelp(t *testing.T) {
	configureShowHelp(write)
	assert.Contains(t, write.String(), util.CliShortName+
		" configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]")
	assert.Contains(t, write.String(), "--cli-profile")
	assert.Contains(t, write.String(), "--cli-output")
	assert.Contains(t, write.String(), "--cli-query")
	assert.Contains(t, write.String(), "--cli-output-num")
	write.Reset()
}

func TestConfigureDeleteHelp(t *testing.T) {
	configureDeleteHelp(write)
	assert.Contains(t, write.String(), util.CliShortName+" configure delete --cli-profile=profileName")
	assert.Contains(t, write.String(), "--cli-profile\n    required    string    "+util.GetMessage(util.MSG_PROFILE_USAGE_TIPS))
	write.Reset()
}

func TestConfigureTestHelp(t *testing.T) {
	configureTestHelp(write)
	expect := "\n" + util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(util.OnLineYear) + " Huawei Technologies Co., Ltd.\n\n" + util.GetMessage(util.MSG_DESCRIPTION_TIPS) + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIPS) + "\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  " + util.CliShortName + " configure test\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestConfigureClearHelp(t *testing.T) {
	configureClearHelp(write)
	expect := "\n" + util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(util.OnLineYear) + " Huawei Technologies Co., Ltd.\n\n" + util.GetMessage(util.MSG_DESCRIPTION_TIPS) + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIPS) + "\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  " + util.CliShortName + " configure clear\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestConfigureSsoHelp(t *testing.T) {
	configureSsoHelp(write)
	expect := "\n" + util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(util.OnLineYear) + " Huawei Technologies Co., Ltd.\n\n" + util.GetMessage(util.MSG_DESCRIPTION_TIPS) + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_SSO_USAGE_TIPS) + "\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  " + util.CliShortName + " configure sso\n"
	expectParam := `
` + util.GetMessage(util.MSG_PARAMS_TIPS) + `
  --cli-operate
    optional    string    ` + util.GetMessageWithTwoParam(util.MSG_OPERATE_USAGE_TIPS, util.BracketJoined(OperateValueList), Login) + `
  --cli-skip-secure-verify
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  --cli-profile
    optional    string    ` + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS) + `
  ` + util.ParamPrefix + CliReadTimeout + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultReadTimeout)) + `
  ` + util.ParamPrefix + CliConnectTimeout + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultConnectTimeout)) + `
`
	assert.Equal(t, expect+expectParam, write.String())
	write.Reset()
}

func TestConfigureOperationHelp(t *testing.T) {
	ConfigureOperationHelp(InitOperation, write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" configure init")
	write.Reset()

	ConfigureOperationHelp(SetOperation, write)
	assert.Contains(t, write.String(), "--cli-retry-count\n    optional    int       "+util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIPS,
		strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount), strconv.Itoa(minRetryCount)))
	assert.Contains(t, write.String(), "--cli-lang\n    optional    string    "+
		util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIPS, util.BracketJoined(GetLangList())))
	write.Reset()

	ConfigureOperationHelp(ShowOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure show [--cli-profile=profileName --cli-output=table "+
		"--cli-query=[name,mode,accessKeyId,secretAccessKey]]")
	assert.Contains(t, write.String(), "--cli-output\n    optional    string    "+
		util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(GetOutputFormatList())))
	write.Reset()

	ConfigureOperationHelp(ListOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure list [--cli-output=table --cli-query=profiles]")
	assert.Contains(t, write.String(), "--cli-query\n    optional    string    "+util.GetMessage(util.MSG_QUERY_USAGE_TIPS))
	write.Reset()

	ConfigureOperationHelp(DeleteOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure delete --cli-profile=profileName")
	assert.Contains(t, write.String(), "--cli-profile\n    required    string    "+util.GetMessage(util.MSG_PROFILE_USAGE_TIPS))
	write.Reset()
}

func TestConfigureHelp(t *testing.T) {
	ConfigureHelp(write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n  "+util.GetMessage(util.MSG_CONFIG_HELP_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_USAGE_TIPS)+"\n  "+util.CliShortName+" configure <operation> --param1=value1 ...")
	if !util.IsWindows() {
		assert.Contains(t, write.String(), util.GetMessage(util.MSG_AVAILABLE_OPERATIONS_TIPS)+"\n  init\n  set\n  list\n  show\n  delete\n  test\n")
	}
	write.Reset()
}

func TestShowCliInfo(t *testing.T) {
	util.SetCliName()
	ShowCliInfo(write)
	expect := "\n" + util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(util.OnLineYear) + " Huawei Technologies Co., Ltd.\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestGetCopyright(t *testing.T) {
	util.SetCliName()
	copyrightStr := getCopyright()
	year := strconv.Itoa(util.OnLineYear)
	expect := "Copyright (c) " + year + " Huawei Technologies Co., Ltd."
	assert.Equal(t, expect, copyrightStr)
}
