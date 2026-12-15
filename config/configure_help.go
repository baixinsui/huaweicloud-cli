// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"fmt"
	"io"
	"strconv"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

// GetShowModeList 构造需要展示的cli-mode列表
func GetShowModeList() []string {
	showModeList := []string{string(common.AkSk), string(common.EcsAgency)}
	showModeList = append(showModeList, string(common.Sso), string(common.AssumeRole))
	return showModeList
}

// GetCheckModeList 构造支持的cli-mode列表
func GetCheckModeList() []string {
	checkModeList := []string{string(common.AkSk), string(common.XAuthToken), string(common.Agency), string(common.EcsAgency)}
	checkModeList = append(checkModeList, string(common.Sso), string(common.AssumeRole))
	return checkModeList
}

// GetOutputFormatList 返回支持的OutputFormat列表
func GetOutputFormatList() []string {
	return []string{util.JsonFormat, util.TableFormat, util.TsvFormat}
}

// GetBoolValueList 返回Bool类型值的列表
func GetBoolValueList() []string {
	return []string{util.TrueStr, util.FalseStr}
}

// GetLevelList 返回支持的日志级别列表
func GetLevelList() []string {
	return []string{util.InfoLevel, util.WarningLevel, util.ErrorLevel}
}

// GetLangList 返回支持的语言列表
func GetLangList() []string {
	return []string{util.LangCn, util.LangEn}
}

func getConfigParamDescTip() map[string]string {
	return map[string]string{CliProfile: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS),
		CliMode:                  util.GetMessageWithOneParam(util.MSG_MODE_USAGE_TIPS, util.BracketJoined(GetShowModeList())),
		CliRegion:                util.GetMessage(util.MSG_REGION_USAGE_TIPS),
		CliProjectId:             util.GetMessage(util.MSG_PROJECTID_USAGE_TIPS),
		CliXProjectId:            util.GetMessage(util.MSG_PROJECTID_HEADER_USAGE_TIPS),
		CliAccessKey:             util.GetMessageWithOneParam(util.MSG_ACCESSKEY_USAGE_TIPS, util.CliShortName),
		CliSecretKey:             util.GetMessageWithOneParam(util.MSG_SECRETKEY_USAGE_TIPS, util.CliShortName),
		CliDomainId:              util.GetMessage(util.MSG_DOMAINID_USAGE_TIPS),
		CliLang:                  util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIPS, util.BracketJoined(GetLangList())),
		CliSecurityToken:         util.GetMessage(util.MSG_SECURITY_TOKEN_USAGE_TIPS),
		CliXAuthToken:            util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS),
		CliReadTimeout:           util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultReadTimeout)),
		CliConnectTimeout:        util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultConnectTimeout)),
		CliRetryCount:            util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIPS, strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount), strconv.Itoa(minRetryCount)),
		CliSsoStartUrl:           util.GetMessage(util.MSG_SSO_START_URL_TIPS),
		CliSsoRegion:             util.GetMessage(util.MSG_SSO_REGION_TIPS),
		CliSsoAccountName:        util.GetMessage(util.MSG_SSO_ACCOUNT_NAME_TIPS),
		CliSsoPermissionSetName:  util.GetMessage(util.MSG_SSO_PERMISSION_SET_NAME_TIPS),
		CliAgDomainId:            util.GetMessage(util.MSG_AGENCY_DOMAIN_ID_USAGE_TIPS),
		CliAgDomainName:          util.GetMessage(util.MSG_AGENCY_DOMAIN_NAME_USAGE_TIPS),
		CliAgName:                util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS),
		CliSourceProfile:         util.GetMessage(util.MSG_SOURCE_PROFILE_USAGE_TIPS),
		CliCustom:                util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		CliCustomKey:             util.GetMessage(util.MSG_CUSTOM_PARAM_KEY_USAGE_TIPS),
		CliSkipSecureVerify:      util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		CliAgreePrivacyStatement: util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		CliWarning:               util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		CliOperate:               util.GetMessageWithTwoParam(util.MSG_OPERATE_USAGE_TIPS, util.BracketJoined(OperateValueList), Login),
	}
}

// GetSysParamDescTip 返回CLI系统参数的描述信息列表
func GetSysParamDescTip() map[string]string {
	sysParamDescTip := map[string]string{
		util.Debug: util.GetMessage(util.MSG_DEBUG_USAGE_TIPS), util.Help: util.GetMessage(util.MSG_HELP_USAGE_TIPS),
		util.Version:      util.GetMessage(util.MSG_VERSION_USAGE_TIPS),
		Interactive:       util.GetMessage(util.MSG_INTERACTIVE_USAGE_TIPS),
		CliEndpoint:       util.GetMessage(util.MSG_ENDPOINT_USAGE_TIPS),
		CliAuthType:       util.GetMessage(util.MSG_AUTH_TYPE_USAGE_TIPS),
		CliJsonInput:      util.GetMessage(util.MSG_JSONINPUT_USAGE_TIPS),
		OutputColsParam:   util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIPS),
		OutputRowsParam:   util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIPS),
		util.CliOutputNum: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIPS),
		CliUserName:       util.GetMessage(util.MSG_USERNAME_USAGE_TIPS),
		CliPassword:       util.GetMessage(util.MSG_PASSWORD_USAGE_TIPS),
		CliDomain:         util.GetMessage(util.MSG_DOMAIN_USAGE_TIPS),
		util.DryRun:       util.GetMessage(util.MSG_DRYRUN_USAGE_TIPS),
		Level:             util.GetMessageWithOneParam(util.MSG_LOG_LEVEL_USAGE_TIPS, util.BracketJoined(GetLevelList())),
		MaxFileSize:       util.GetMessageWithThreeParam(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIPS, strconv.Itoa(MinFileSizeValue), strconv.Itoa(MaxFileSizeValue), strconv.Itoa(util.DefaultFileSizeValue)),
		MaxFileNum:        util.GetMessageWithOneParam(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIPS, strconv.Itoa(util.DefaultFileNumValue)),
		RetentionPeriod:   util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIPS),
		JsonFilterParam:   util.GetMessage(util.MSG_JSON_FILTER_USAGE_TIPS),
		TemplateId:        util.GetMessage(util.MSG_TEMPLATE_ID_USAGE_TIPS),
		DownloadPath:      util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_PATH_USAGE_TIPS),
		CliOutput:         util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(GetOutputFormatList())),
		util.CliQuery:     util.GetMessage(util.MSG_QUERY_USAGE_TIPS),
		CliWaiter:         util.GetMessage(util.MSG_PARAM_WAITER_TIPS),
		util.Skeleton:     util.GetMessage(util.MSG_JSON_SKELETON_USAGE_TIPS),
	}
	for param, tips := range getConfigParamDescTip() {
		sysParamDescTip[param] = tips
	}
	return sysParamDescTip
}

// FormatPrintWithOutParamHelp 打印无参数系统命令的help信息,如configure init/version/log show等
func FormatPrintWithOutParamHelp(write io.Writer, description string, command string) {
	ShowCliInfo(write)
	util.WritePrint(write, "%s\n%s\n\n%s\n%s\n", util.GetMessage(util.MSG_DESCRIPTION_TIPS),
		util.SpaceStr+description, util.GetMessage(util.MSG_USAGE_TIPS), util.SpaceStr+command)
}

// FormatPrintHasParamHelp 打印有参数系统命令的help信息,如configure set/configure sso等
func FormatPrintHasParamHelp(write io.Writer, description string, command string) {
	ShowCliInfo(write)
	util.WritePrint(write, "%s\n%s\n\n%s\n%s\n", util.GetMessage(util.MSG_DESCRIPTION_TIPS),
		util.SpaceStr+description, util.GetMessage(util.MSG_USAGE_TIPS), util.SpaceStr+command)
	util.WritePrint(write, "%s%s%s", util.NewlineSeparator, util.GetMessage(util.MSG_PARAMS_TIPS), util.NewlineSeparator)
}

// FormatPrintOperationHelp 返回各Operation的help信息,如configure/version/update/log等
func FormatPrintOperationHelp(write io.Writer, description string, command string, subcommandList []string) {
	FormatPrintWithOutParamHelp(write, description, command)
	if len(subcommandList) == 0 {
		return
	}
	util.WritePrint(write, "%s%s%s", util.NewlineSeparator, util.GetMessage(util.MSG_AVAILABLE_OPERATIONS_TIPS), util.NewlineSeparator)
	for _, cmd := range subcommandList {
		util.NoteWrite(write, util.SpaceStr+cmd)
	}
}

func configureInitHelp(write io.Writer) {
	configureInitCommand := util.CliShortName + " configure init"
	FormatPrintWithOutParamHelp(write, util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS), configureInitCommand)
}

func GetNonParams() []string {
	return []string{}
}

func GetTemplateListParams() []string {
	return []string{ProfileOldParam, CliSkipSecureVerify, CliOutput, util.CliQuery, OutputRowsOldParam,
		OutputColsOldParam, OutputNumOldParam, JsonFilterOldParam, ReadTimeoutOldParam, ConnectTimeoutOldParam}
}

func GetTemplateDownloadParams() []string {
	return []string{TemplateId, DownloadPath, ProfileOldParam, CliSkipSecureVerify, ReadTimeoutOldParam, ConnectTimeoutOldParam}
}

func GetUpdateParams() []string {
	return []string{CliSkipSecureVerify, ProfileOldParam, ReadTimeoutOldParam, ConnectTimeoutOldParam}
}

// GetLogSetParams 获取用于log set命令的参数
func GetLogSetParams() []string {
	return []string{Level, MaxFileSize, MaxFileNum, RetentionPeriod}
}

func configureSsoHelp(write io.Writer) {
	configureSsoCommand := util.CliShortName + " configure sso"
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_SSO_USAGE_TIPS), configureSsoCommand)
	configureHelpParamPrint(GetConfigureSsoParams(), write)
}

// GetConfigureSsoParams 获取用于configure sso命令的参数
func GetConfigureSsoParams() []string {
	return []string{CliOperate, CliSkipSecureVerify, ProfileOldParam, ReadTimeoutOldParam, ConnectTimeoutOldParam}
}

func configureSetHelp(write io.Writer) {
	configureSetCommand := util.CliShortName + " configure set --cli-profile=profileName --param1=value1 ..."
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIPS), configureSetCommand)
	configureHelpParamPrint(GetConfigureSetParams(), write)
}

// GetConfigureSetParams 获取用于configure set命令的参数
func GetConfigureSetParams() []string {
	configureSetParams := []string{ProfileOldParam, ModeOldParam, RegionOldParam, AccessKeyOldParam, SecretKeyOldParam, XAuthTokenOldParam, SecurityTokenOldParam,
		LangOldParam, ProjectIdOldParam, DomainIdOldParam, CustomOldParam, ReadTimeoutOldParam, ConnectTimeoutOldParam, RetryCountOldParam, CliSkipSecureVerify,
		CliAgDomainName, CliAgDomainId, CliAgName, CliSourceProfile, CliWarning}
	configureSetParams = addPrivacyParam(configureSetParams)
	return AddSsoParam(configureSetParams)
}

// 添加是否同意隐私声明相关参数
func addPrivacyParam(params []string) []string {
	return append(params, CliAgreePrivacyStatement)
}

// AddSsoParam 添加Sso相关参数
func AddSsoParam(params []string) []string {
	return append(params, SsoAuthentication...)
}

func configureListHelp(write io.Writer) {
	configureListCommand := util.CliShortName + " configure list [--cli-output=table --cli-query=profiles]"
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIPS), configureListCommand)
	configureHelpParamPrint(GetConfigureListParams(), write)
}

// GetConfigureListParams 获取用于configure list命令的参数
func GetConfigureListParams() []string {
	return []string{CustomOldParam, CliOutput, util.CliQuery, OutputRowsOldParam, OutputColsOldParam, OutputNumOldParam, JsonFilterOldParam}
}

func configureShowHelp(write io.Writer) {
	configureShowCommand := util.CliShortName + " configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]"
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIPS), configureShowCommand)
	configureHelpParamPrint(GetConfigureShowParams(), write)
}

// GetConfigureShowParams 获取用于configure show命令的参数
func GetConfigureShowParams() []string {
	return []string{ProfileOldParam, CustomOldParam, CliOutput, util.CliQuery, OutputRowsOldParam, OutputColsOldParam, OutputNumOldParam, JsonFilterOldParam}
}

func configureDeleteHelp(write io.Writer) {
	configureDeleteCommand := util.CliShortName + " configure delete --cli-profile=profileName"
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIPS), configureDeleteCommand)
	reservedParamOptions := GetSysParamDescTip()
	for _, param := range GetConfigureDeleteParams() {
		if standardParamWithCli, ok := ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}
		if param == CliProfile {
			util.WritePrint(write, "  --%v\n    required    string    %v\n", param, util.GetMessage(util.MSG_PROFILE_USAGE_TIPS))
		} else if util.IsElemInSlice(param, BoolTypeParams) {
			util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, reservedParamOptions[param])
		} else {
			util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
		}
	}
}

// GetConfigureDeleteParams 获取用于configure delete命令的参数
func GetConfigureDeleteParams() []string {
	return []string{ProfileOldParam, CustomOldParam, CustomKeyOldParam}
}

func configureTestHelp(write io.Writer) {
	FormatPrintWithOutParamHelp(write, util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIPS), util.CliShortName+" configure test")
}

func configureClearHelp(write io.Writer) {
	configureDeleteAllCommand := util.CliShortName + " configure clear"
	FormatPrintWithOutParamHelp(write, util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIPS), configureDeleteAllCommand)
}

func configureHelpParamPrint(params []string, write io.Writer) {
	for _, param := range params {
		if util.IsElemInSlice(param, GetExpiredParams()) {
			continue
		}
		if standardParamWithCli, ok := ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}
		PrintOptionalParamTipWhenHelp(write, param, GetSysParamDescTip())
	}
}

func GetExpiredParams() []string {
	return []string{OutputRowsOldParam, OutputColsOldParam, JsonFilterOldParam, OutputRowsParam, OutputColsParam, JsonFilterParam}
}

// PrintOptionalParamTipWhenHelp 输出系统命令的参数列表的帮助信息
func PrintOptionalParamTipWhenHelp(write io.Writer, param string, reservedParamOptions map[string]string) {
	if util.IsElemInSlice(param, IntTypeParams) {
		util.WritePrint(write, "  --%v\n    optional    int       %v\n", param, reservedParamOptions[param])
	} else if util.IsElemInSlice(param, BoolTypeParams) {
		util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, reservedParamOptions[param])
	} else {
		util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
	}
}

// ConfigureOperationHelp configure的各Operation命令的帮助信息
func ConfigureOperationHelp(operation string, write io.Writer) {
	if operationFunc, ok := ConfigureOperationHelpMap[operation]; ok {
		operationFunc(write)
		return
	}
}

// ConfigureHelp configure帮助信息
func ConfigureHelp(write io.Writer) {
	configureCommand := util.CliShortName + " configure <operation> --param1=value1 ..."
	FormatPrintOperationHelp(write, util.GetMessage(util.MSG_CONFIG_HELP_TIPS), configureCommand, GetConfigureCmd())
}

// GetConfigureCmd 获取configure命令支持的Operation
func GetConfigureCmd() []string {
	return []string{InitOperation, SetOperation, ListOperation, ShowOperation,
		DeleteOperation, TestOperation, ClearOperation, SsoOperation}
}

// ShowCliInfo 打印版权信息
func ShowCliInfo(write io.Writer) {
	util.WritePrint(write, "\n%s\n\n", fmt.Sprintf(trademark, util.CliFullName, util.CliVersion, getCopyright()))
}

func getCopyright() string {
	return fmt.Sprintf("Copyright (c) %d Huawei Technologies Co., Ltd.", util.OnLineYear)
}
