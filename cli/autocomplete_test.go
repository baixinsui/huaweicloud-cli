// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/chnsz/go-prompt"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
)

func TestParseCompletion(t *testing.T) {
	complete := ParseCompletion(util.NullString, "0")
	assert.Nil(t, complete)
	complete = ParseCompletion("test", "aa")
	assert.Nil(t, complete)
	complete = ParseCompletion(util.OneSpaceStr, "0")
	assert.Equal(t, &Complete{}, complete)
	line := util.CliShortName + " --help css ShowPolicy "
	complete = ParseCompletion(line, strconv.Itoa(len(line)))
	completion := &Complete{
		Args:        []string{"css", "ShowPolicy"},
		CurrentArgs: util.NullString,
		Parameter:   []string{util.ParamPrefix + util.Help},
	}
	assert.Equal(t, completion, complete)
}

func TestAutoCompletion(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	commandLind := util.CliShortName + " --help "
	complete := ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
	suggests := complete.AutoCompletion(model.NewMiddleContext(ctx.Command.Conf, nil))
	assert.True(t, len(suggests) >= 7)

	commandLind = util.CliShortName + " --"
	complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
	suggests = complete.AutoCompletion(model.NewMiddleContext(ctx.Command.Conf, nil))
	assert.Contains(t, suggests, prompt.Suggest{Text: util.ParamPrefix + util.Help, Description: util.GetMessage(util.MSG_HELP_USAGE_TIPS)})

	commandLind = util.CliShortName + " -y --debug --help VPC ListVpcs "
	complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
	suggests = complete.AutoCompletion(model.NewMiddleContext(ctx.Command.Conf, nil))
	assert.NotEmpty(t, suggests)
	for _, suggest := range suggests {
		assert.Contains(t, suggest.Text, util.ParamPrefix+config.CliRegion+util.EqualSign)
	}

	commandLind = util.CliShortName + " ECS Del"
	complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
	suggests = complete.AutoCompletion(model.NewMiddleContext(ctx.Command.Conf, nil))
	assert.Contains(t, suggests, prompt.Suggest{Text: "DeleteServers", Description: "DeleteServers"})

	commandLind = util.CliShortName + " --cli-lang="
	complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
	suggests = complete.AutoCompletion(model.NewMiddleContext(ctx.Command.Conf, nil))
	assert.Len(t, suggests, 0)

	commandLind = util.CliShortName + " -- "
	complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
	suggests = complete.AutoCompletion(model.NewMiddleContext(ctx.Command.Conf, nil))
	assert.Len(t, suggests, 0)

	commandLind = util.CliShortName + " update "
	complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
	suggests = complete.AutoCompletion(model.NewMiddleContext(ctx.Command.Conf, nil))
	assert.Len(t, suggests, len(config.GetUpdateParams()))

	commandLind = util.CliShortName + " --cli-mode="
	complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
	suggests = complete.AutoCompletion(model.NewMiddleContext(ctx.Command.Conf, nil))
	assert.Len(t, suggests, len(config.GetShowModeList()))
	config.TimeoutMap[config.ReadTimeoutOldParam] = config.DefaultReadTimeout * time.Second
	config.TimeoutMap[config.ConnectTimeoutOldParam] = config.DefaultConnectTimeout * time.Second
}

func TestGetSysCommandPromptSuggest_Configure(t *testing.T) {
	tempInteractive := util.InteractiveMode
	util.InteractiveMode = true
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = common.InputParams{config.CliMode: &common.InputParam{Value: string(common.AkSk), IsCustom: false}}
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	result := getSysCommandPromptSuggest(ctx, config.GetConfigureSetParams())
	assert.Len(t, result, len(config.GetConfigureSetParams())-2)
	assert.NotContains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CliCustom, Description: util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(config.BoolValueList))})
	assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CliProfile, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS)})

	ctx.InputParams = common.InputParams{config.CliCustom: &common.InputParam{Value: util.TrueStr, IsCustom: false}}
	ctx.Command.Operation = config.DeleteOperation
	result = getSysCommandPromptSuggest(ctx, config.GetConfigureDeleteParams())
	assert.Len(t, result, len(config.GetConfigureDeleteParams())-1)
	assert.NotContains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CliCustom, Description: util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(config.BoolValueList))})
	assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CliProfile, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIPS)})
	util.InteractiveMode = tempInteractive
}

func TestGetSysCommandPromptSuggest(t *testing.T) {
	tempInteractive := util.InteractiveMode
	util.InteractiveMode = true
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramList := []string{config.CliProfile, config.Interactive}
	result := getSysCommandPromptSuggest(ctx, paramList)
	expectedResult := []prompt.Suggest{{Text: util.ParamPrefix + config.CliProfile, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS)}}
	assert.Equal(t, expectedResult, result)

	ctx.InputParams = common.InputParams{"--deBug": &common.InputParam{Value: util.NullString, IsCustom: false}, config.CliRegion: &common.InputParam{Value: "xx", IsCustom: false}}
	result = getSysCommandPromptSuggest(ctx, getSysParams())
	assert.Len(t, result, len(getSysParams())-3)
	assert.NotContains(t, result, prompt.Suggest{Text: util.ParamPrefix + util.Debug, Description: util.GetMessage(util.MSG_DEBUG_USAGE_TIPS)})
	assert.NotContains(t, result, prompt.Suggest{Text: config.CliRegion, Description: util.GetMessage(util.MSG_REGION_USAGE_TIPS)})
	assert.NotContains(t, result, prompt.Suggest{Text: config.CliUserName, Description: util.GetMessage(util.MSG_USERNAME_USAGE_TIPS)})
	assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CliAgDomainName, Description: util.GetMessage(util.MSG_AGENCY_DOMAIN_NAME_USAGE_TIPS)})
	assert.NotContains(t, result, prompt.Suggest{Text: config.CliXAuthToken, Description: util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS)})
	assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CliProfile, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS)})
	assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CliXProjectId, Description: util.GetMessage(util.MSG_PROJECTID_HEADER_USAGE_TIPS)})

	ctx.InputParams = common.InputParams{config.CliRegion: &common.InputParam{Value: "xx", IsCustom: false}}
	ctx.Command.SetHelp(true)
	result = getSysCommandPromptSuggest(ctx, getSysParams())
	assert.Len(t, result, 0)
	ctx.Command.SetHelp(false)

	complete := Complete{Parameter: []string{"--Debug", "--level=ss", "--cli-profile=xx"}}
	params, err := buildInputParams(ctx.Command, complete.Parameter)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = params
	result = getSysCommandPromptSuggest(ctx, getSysParams())
	assert.Len(t, result, len(getSysParams())-3)
	assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CliAccessKey,
		Description: util.GetMessageWithOneParam(util.MSG_ACCESSKEY_USAGE_TIPS, util.CliShortName)})
	util.InteractiveMode = tempInteractive
}

func TestParseLineForAutoCompletion(t *testing.T) {
	line := util.CliShortName + " css ShowPolicy "
	result := parseLineForAutoCompletion(line, len(line))
	expectResult := []string{util.CliShortName, "css", "ShowPolicy", util.NullString}
	assert.Equal(t, expectResult, result)

	line = util.CliShortName + ` ELB CreateCertificate/v3 --cli-region="br-iaas-odin1" --certificate.certificate="
aa" --dryrun --project_id=4ff018c314844f5fbaed94936df31948`
	result = parseLineForAutoCompletion(line, len(line))
	expectResult = []string{util.CliShortName, "ELB", "CreateCertificate/v3", `--cli-region="br-iaas-odin1"`,
		`--certificate.certificate="
aa"`, util.ParamPrefix + util.DryRun, "--project_id=4ff018c314844f5fbaed94936df31948"}
	assert.Equal(t, expectResult, result)

	line = util.CliShortName + "    configure set "
	result = parseLineForAutoCompletion(line, len(line))
	expectResult = []string{util.CliShortName, model.ConfigureOperate, config.SetOperation, util.NullString}
	assert.Equal(t, expectResult, result)

	line = util.CliShortName + ` vpc "listvpcs" --project_name="\" ="\"" " --project_id="\" ="\"" `
	result = parseLineForAutoCompletion(line, len(line))
	expectResult = []string{
		util.CliShortName,
		"vpc",
		`"listvpcs"`,
		`--project_name="\" ="\"" "`,
		`--project_id="\" ="\"" `,
	}
	assert.Equal(t, expectResult, result)

	line = util.CliShortName + ` SMN PublishMessage --message_structure="{ \"hps\": { \"msg\": { \"type\": 1, ` +
		`\"body\": { \"paramKey\": \"value\" } } } }" --mess_struct="{ "hps": { "msg": { "type": 1, "body": { "paramKey": "value" } } } }" `
	result = parseLineForAutoCompletion(line, len(line))
	expectResult = []string{
		util.CliShortName,
		"SMN",
		"PublishMessage",
		`--message_structure="{ \"hps\": { \"msg\": { \"type\": 1, \"body\": { \"paramKey\": \"value\" } } } }"`,
		`--mess_struct="{ "hps": { "msg": { "type": 1, "body": { "paramKey": "value" } } } }"`,
		util.NullString,
	}
	assert.Equal(t, expectResult, result)

}

func TestGetServiceParam(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "testNotExistService"
	ctx.InputParams = common.InputParams{config.CliRegion: &common.InputParam{Value: "br-iaas-odin1", IsCustom: false}}
	complete := &Complete{Parameter: []string{"--cli-region=br-iaas-odin1"}}
	result := complete.getServiceParam(ctx)
	assert.Len(t, result, 0)
	ctx.Command.Service = "ECS"
	ctx.Command.Operation = "ListServers"
	result = complete.getServiceParam(ctx)
	assert.Len(t, result, 0)
	ctx.Command.Operation = "DeleteServers"
	complete.CurrentArgs = "--project-id=test"
	result = complete.getServiceParam(ctx)
	assert.Len(t, result, 0)
	ctx.InputParams = common.InputParams{config.CliRegion: &common.InputParam{Value: "cn-north-4", IsCustom: false},
		model.ApiParamProjectId: &common.InputParam{Value: "test", IsCustom: false}}
	complete.CurrentArgs = util.NullString
	complete.Parameter = append(complete.Parameter, "--project_id=test")
	ctx.Command.SetHelp(true)
	result = complete.getServiceParam(ctx)
	assert.Len(t, result, 0)
}

func TestIsNeedChangeDescription(t *testing.T) {
	param := common.InnerParam{Name: []string{config.ProjectIdOldParam}}
	result := isNeedChangeDescription(param, "测试")
	assert.True(t, result)
	param = common.InnerParam{Name: []string{model.ApiParamProjectId}}
	result = isNeedChangeDescription(param, "测试")
	assert.False(t, result)
	param = common.InnerParam{Name: []string{model.ApiParamProjectId}, Position: model.ParamPositionPath}
	result = isNeedChangeDescription(param, "测试")
	assert.True(t, result)
	param = common.InnerParam{Name: []string{model.ApiParamProjectId}, Position: model.ParamPositionPath}
	result = isNeedChangeDescription(param, "CodeArts")
	assert.False(t, result)
}

var (
	configSetResult        []prompt.Suggest
	configListResult       []prompt.Suggest
	configShowResult       []prompt.Suggest
	configDeleteResult     []prompt.Suggest
	logSetResult           []prompt.Suggest
	templateListResult     []prompt.Suggest
	templateDownloadResult []prompt.Suggest
)

func forGetConfigParamTest() map[string][]prompt.Suggest {
	buildConfigParamPromptsForTest()
	return map[string][]prompt.Suggest{
		config.SetOperation:    configSetResult,
		config.ListOperation:   configListResult,
		config.ShowOperation:   configShowResult,
		config.DeleteOperation: configDeleteResult,
	}
}

func buildConfigParamPromptsForTest() {
	configSetResult = []prompt.Suggest{}
	reservedParamOptions := config.GetSysParamDescTip()
	for _, param := range config.GetConfigureSetParams() {
		paramWithCli, ok := config.ReservedParamLib[param]
		if ok {
			param = paramWithCli
		}
		configSetResult = append(configSetResult, prompt.Suggest{Text: util.ParamPrefix + param, Description: reservedParamOptions[param]})
	}
	configListResult = []prompt.Suggest{
		{Text: util.ParamPrefix + config.CliCustom, Description: util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(config.BoolValueList))},
		{Text: util.ParamPrefix + config.CliOutput, Description: util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(config.GetOutputFormatList()))},
		{Text: util.ParamPrefix + util.CliQuery, Description: util.GetMessage(util.MSG_QUERY_USAGE_TIPS)},
		{Text: util.ParamPrefix + util.CliOutputNum, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIPS)},
	}
	configShowResult = []prompt.Suggest{
		{Text: util.ParamPrefix + config.CliProfile, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS)},
		{Text: util.ParamPrefix + config.CliCustom, Description: util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(config.BoolValueList))},
		{Text: util.ParamPrefix + config.CliOutput, Description: util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(config.GetOutputFormatList()))},
		{Text: util.ParamPrefix + util.CliQuery, Description: util.GetMessage(util.MSG_QUERY_USAGE_TIPS)},
		{Text: util.ParamPrefix + util.CliOutputNum, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIPS)},
	}
	configDeleteResult = []prompt.Suggest{
		{Text: util.ParamPrefix + config.CliProfile, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIPS)},
		{Text: util.ParamPrefix + config.CliCustom, Description: util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(config.BoolValueList))},
		{Text: util.ParamPrefix + config.CliCustomKey, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_KEY_USAGE_TIPS)},
	}
}

func buildLogParamPromptsForTest() {
	logSetResult = []prompt.Suggest{
		{Text: util.ParamPrefix + config.Level, Description: util.GetMessageWithOneParam(util.MSG_LOG_LEVEL_USAGE_TIPS, util.BracketJoined(config.GetLevelList()))},
		{Text: util.ParamPrefix + config.MaxFileSize, Description: util.GetMessageWithThreeParam(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIPS, "1", "100", strconv.Itoa(util.DefaultFileSizeValue))},
		{Text: util.ParamPrefix + config.MaxFileNum, Description: util.GetMessageWithOneParam(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIPS, strconv.Itoa(util.DefaultFileNumValue))},
		{Text: util.ParamPrefix + config.RetentionPeriod, Description: util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIPS)},
	}
}

func forGetTemplateParamTest() map[string][]prompt.Suggest {
	templateListResult = []prompt.Suggest{
		{Text: util.ParamPrefix + config.CliProfile, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS)},
		{Text: util.ParamPrefix + config.CliSkipSecureVerify, Description: util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(config.BoolValueList))},
		{Text: util.ParamPrefix + config.CliOutput, Description: util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(config.GetOutputFormatList()))},
		{Text: util.ParamPrefix + util.CliQuery, Description: util.GetMessage(util.MSG_QUERY_USAGE_TIPS)},
		{Text: util.ParamPrefix + util.CliOutputNum, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIPS)},
		{Text: util.ParamPrefix + config.CliReadTimeout, Description: util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultReadTimeout))},
		{Text: util.ParamPrefix + config.CliConnectTimeout, Description: util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultConnectTimeout))},
	}
	templateDownloadResult = []prompt.Suggest{
		{Text: util.ParamPrefix + config.TemplateId, Description: util.GetMessage(util.MSG_TEMPLATE_ID_USAGE_TIPS)},
		{Text: util.ParamPrefix + config.DownloadPath, Description: util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_PATH_USAGE_TIPS)},
		{Text: util.ParamPrefix + config.CliProfile, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS)},
		{Text: util.ParamPrefix + config.CliSkipSecureVerify, Description: util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(config.BoolValueList))},
		{Text: util.ParamPrefix + config.CliReadTimeout, Description: util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultReadTimeout))},
		{Text: util.ParamPrefix + config.CliConnectTimeout, Description: util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultConnectTimeout))},
	}
	return map[string][]prompt.Suggest{
		config.ListOperation:     templateListResult,
		config.DownloadOperation: templateDownloadResult,
	}
}

func TestGetSystemCommandParam_Configure(t *testing.T) {
	complete := &Complete{}
	var result []prompt.Suggest
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result = complete.getSystemCommandParam(ctx)
	assert.Len(t, result, 0)
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = common.InputParams{"test": &common.InputParam{Value: "cn", HasParsed: true}}
	result = complete.getSystemCommandParam(ctx)
	assert.Len(t, result, 0)
	ctx.InputParams = make(common.InputParams)
	complete.CurrentArgs = "--cli-lang="
	result = complete.getSystemCommandParam(ctx)
	assert.Equal(t, []prompt.Suggest{{Text: `--cli-lang="cn"`, Description: util.NullString},
		{Text: `--cli-lang="en"`, Description: util.NullString}}, result)

	configParamPrompt := forGetConfigParamTest()
	complete.CurrentArgs = util.NullString
	ctx.InputParams = make(common.InputParams)
	for _, v := range []string{util.LangCn, util.LangEn} {
		ctx.Command.Conf.Configuration.Language = v
		for _, val := range []string{config.SetOperation, config.ListOperation, config.ShowOperation, config.DeleteOperation, config.InitOperation, config.TestOperation, config.DefaultStr} {
			ctx.Command.Operation = val
			result = complete.getSystemCommandParam(ctx)
			suggests, ok := configParamPrompt[val]
			if !ok {
				suggests = []prompt.Suggest{}
			}
			if val == config.SetOperation {
				assert.Equal(t, 0, len(suggests)-len(result))
				assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CliXAuthToken, Description: util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS)})
			} else {
				assert.EqualValues(t, suggests, result)
			}
		}
	}
}

func TestGetSystemCommandParam(t *testing.T) {
	complete := &Complete{}
	var result []prompt.Suggest
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	buildLogParamPromptsForTest()
	for _, v := range []string{util.LangCn, util.LangEn} {
		ctx.Command.Conf.Configuration.Language = v
		templateParamPrompt := forGetTemplateParamTest()
		ctx.Command.Service = model.LogOperate
		ctx.Command.Operation = config.SetOperation
		result = complete.getSystemCommandParam(ctx)
		assert.Equal(t, logSetResult, result)

		ctx.Command.Operation = config.ShowOperation
		result = complete.getSystemCommandParam(ctx)
		assert.Len(t, result, 0)

		ctx.Command.Service = model.TemplateOperate
		for _, val := range []string{config.ListOperation, config.DownloadOperation} {
			ctx.Command.Operation = val
			result = complete.getSystemCommandParam(ctx)
			assert.Equal(t, templateParamPrompt[val], result)
		}
	}
}

func TestGetSystemParam(t *testing.T) {
	complete := Complete{Args: []string{model.ConfigureOperate}, CurrentArgs: util.NullString}
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = model.ConfigureOperate
	param := complete.getSystemParam(ctx)
	expectResult := []prompt.Suggest{
		{Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS)},
		{Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIPS)},
		{Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIPS)},
		{Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIPS)},
		{Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIPS)},
		{Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIPS)},
		{Text: config.ClearOperation, Description: util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIPS)},
	}
	assert.Equal(t, append(expectResult, prompt.Suggest{Text: config.SsoOperation, Description: util.GetMessage(util.MSG_CONFIG_SSO_USAGE_TIPS)}), param)

	param = complete.getSystemParam(ctx)
	assert.Equal(t, append(expectResult, prompt.Suggest{Text: config.SsoOperation, Description: util.GetMessage(util.MSG_CONFIG_SSO_USAGE_TIPS)}), param)

	complete = Complete{Args: []string{model.AutoCompleteOperate}, CurrentArgs: util.NullString}
	expectResult = []prompt.Suggest{
		{Text: config.On, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIPS)},
		{Text: config.Off, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIPS)},
	}
	ctx.Command.Service = model.AutoCompleteOperate
	param = complete.getSystemParam(ctx)
	assert.Equal(t, expectResult, param)

	complete = Complete{Args: []string{model.LogOperate}, CurrentArgs: util.NullString}
	expectResult = []prompt.Suggest{
		{Text: config.SetOperation, Description: util.GetMessage(util.MSG_LOG_SET_USAGE_TIPS)},
		{Text: config.ShowOperation, Description: util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIPS)},
	}
	ctx.Command.Service = model.LogOperate
	param = complete.getSystemParam(ctx)
	assert.Equal(t, expectResult, param)
}

func TestCombApiAndVersion(t *testing.T) {
	version := combApiAndVersion("aa", "bb")
	assert.Equal(t, "aa/bb", version)
	version = combApiAndVersion("aa", util.NullString)
	assert.Equal(t, "aa/", version)
}

func buildContextForTest() (*model.Context, error) {
	ctx, err := prepareContextForTest(nil)
	if err != nil {
		return nil, err
	}
	ctx.Command.Service = "VPC"
	ctx.Command.Operation = "CreateVpc/v3"
	ctx.Command.IsMultipleVersion = true
	ctx.Command.SetAutoComplete(false)
	tmpRegion := &common.InputParam{Value: "cn-north-4", IsCustom: false, IsEncrypt: false, HasParsed: true}
	endpoints, err := resource.GetMetaReader().GetServiceEndpoints(ctx.Command)
	if err != nil || len(endpoints.GroupList) == 0 {
		return nil, err
	}
	ctx.Command.HostList = getIamHostByRegion(tmpRegion.Value, endpoints)
	if len(ctx.Command.HostList) == 0 {
		return nil, err
	}
	if err = resource.GetMetaReader().GetApiDetails(ctx.Command); err != nil {
		return nil, err
	}
	ctx.Command.Request.HostList = ctx.Command.HostList
	return ctx, nil
}

func TestCompleteParamValues_empty(t *testing.T) {
	complete := Complete{}
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, complete.completeParamValues(ctx, &common.InputParam{}), 0)
}

func TestCompleteParamValues(t *testing.T) {
	complete := Complete{CurrentArgs: "--="}
	ctx, err := buildContextForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	tmpRegion := &common.InputParam{Value: "cn-north-4", IsCustom: false, IsEncrypt: false, HasParsed: true}
	assert.Len(t, complete.completeParamValues(ctx, &common.InputParam{}), 0)
	complete.CurrentArgs = "--vpc.name="
	got := complete.completeParamValues(ctx, tmpRegion)
	// embed 数据源下 VPC 服务可返回 vpc.name 参数建议（含默认值），故不断言为空
	assert.NotEmpty(t, got)
	assert.Contains(t, got[0].Text, "--vpc.name=")
	complete.CurrentArgs = "--cli-region="
	suggests := complete.completeParamValues(ctx, tmpRegion)
	assert.NotEmpty(t, suggests)
	assert.Contains(t, suggests, prompt.Suggest{Text: `--cli-region="cn-north-4"`})

	complete.CurrentArgs = "--cli-lang="
	except := []prompt.Suggest{{Text: `--cli-lang="cn"`, Description: util.NullString},
		{Text: `--cli-lang="en"`, Description: ""}}
	assert.Equal(t, except, complete.completeParamValues(ctx, tmpRegion))

	complete.CurrentArgs = "--cli-region="
	ctx.InputParams = common.InputParams{model.ApiParamProjectId: &common.InputParam{Value: "test", HasParsed: true}}
	promptProjectIDs = map[string]string{"test": "cn-north-4"}
	assert.Equal(t, []prompt.Suggest{{Text: `--cli-region="cn-north-4"`, Description: util.NullString}},
		complete.completeParamValues(ctx, tmpRegion))
	promptProjectIDs = map[string]string{}

	ctx.Command.SetHelp(true)
	regionSuggests := complete.completeParamValues(ctx, tmpRegion)
	assert.NotEmpty(t, regionSuggests)
	assert.Contains(t, regionSuggests, prompt.Suggest{Text: `--cli-region="cn-north-4"`})

	complete.CurrentArgs = "--cc="
	ctx.Command.SetHelp(false)
	assert.Len(t, complete.completeParamValues(ctx, tmpRegion), 0)

	complete.CurrentArgs = "--test="
	ctx.Command.Params = make([]common.InnerParam, 0)
	assert.Len(t, complete.completeParamValues(ctx, tmpRegion), 0)
}

func TestGetParamValueFromYaml(t *testing.T) {
	param := common.InnerParam{Name: []string{"test"}, ParamType: string(model.BooleanType)}
	paramValues := getParamValueFromYaml(param, "--test=")
	assert.Equal(t, []prompt.Suggest{{Text: "--test=false"}, {Text: "--test=true"}}, paramValues)
	param.ParamType = string(model.StringType)
	param.EnumValue = []interface{}{"zh-CN", "en-US"}
	paramValues = getParamValueFromYaml(param, "--test=")
	assert.Equal(t, []prompt.Suggest{{Text: `--test="en-US"`}, {Text: `--test="zh-CN"`}}, paramValues)
	param.EnumValue = nil
	param.Default = "chinaPR"
	paramValues = getParamValueFromYaml(param, "--test=")
	assert.Equal(t, []prompt.Suggest{{Text: `--test="chinaPR"`}}, paramValues)

	param.ParamType = string(model.IntegerType)
	param.Default = 1
	paramValues = getParamValueFromYaml(param, "--test=")
	assert.Equal(t, []prompt.Suggest{{Text: "--test=1"}}, paramValues)

	param.Default = nil
	paramValues = getParamValueFromYaml(param, "--test=")
	assert.Len(t, paramValues, 0)
}

func TestCompleteRegionValue(t *testing.T) {
	complete := Complete{
		CurrentArgs: util.NullString,
		Parameter:   []string{"--region=cn-xx-2"},
	}

	regionList := []string{"cn-north-7"}
	suggests := complete.completeRegionValue(config.RegionOldParam, "cn-xx-2", regionList)
	except := []prompt.Suggest{{Text: `--cli-region="cn-north-7"`}}
	assert.ElementsMatch(t, except, suggests)

	complete.CurrentArgs = "--cl"
	complete.Parameter = []string{"--cc=vv", "--region=cn-xx-3", "--test.1=vv"}
	regionList = []string{"cn-xx-4", "cn-xx-2"}
	suggests = complete.completeRegionValue(config.RegionOldParam, "cn-xx-3", regionList)
	except = []prompt.Suggest{
		{Text: `--cli-region="cn-xx-2"`},
		{Text: `--cli-region="cn-xx-4"`},
	}
	assert.ElementsMatch(t, except, suggests)

	complete.CurrentArgs = "--reg"
	complete.Parameter = []string{"--reg"}
	regionList = []string{"cn-xx-7", "cn-xx-1"}
	suggests = complete.completeRegionValue(util.NullString, "cn-xx-2", regionList)
	except = []prompt.Suggest{
		{Text: `--region="cn-xx-1"`},
		{Text: `--region="cn-xx-7"`},
	}
	assert.ElementsMatch(t, except, suggests)

	complete.CurrentArgs = "--cli-region=c"
	complete.Parameter = []string{"--region=cn-xx-2", "--cli-region=c"}
	regionList = []string{"cn-xx-7", "cn-xx-1"}
	suggests = complete.completeRegionValue(config.CliRegion, "c", regionList)
	except = []prompt.Suggest{
		{Text: `--cli-region="cn-xx-1"`},
		{Text: `--cli-region="cn-xx-7"`},
	}
	assert.ElementsMatch(t, except, suggests)

	complete.CurrentArgs = "--r"
	complete.Parameter = []string{"--r", "--cli-region=cn-xx-2"}
	regionList = []string{"cn-xx-7", "cn-xx-1"}
	suggests = complete.completeRegionValue(config.CliRegion, "cn-xx-2", regionList)
	assert.Len(t, suggests, 0)
}

func TestCompleteSysParamValues(t *testing.T) {
	command := model.NewCommand()
	command.Service = model.ConfigureOperate
	command.Operation = config.SetOperation
	complete := &Complete{Args: []string{model.ConfigureOperate, config.SetOperation}, CurrentArgs: "test"}
	suggests := complete.completeSysParamValues(command)
	assert.Len(t, suggests, 0)

	complete.CurrentArgs = "--lang"
	suggests = complete.completeSysParamValues(command)
	assert.Len(t, suggests, 0)

	complete.CurrentArgs = "--="
	suggests = complete.completeSysParamValues(command)
	assert.Len(t, suggests, 0)

	complete.CurrentArgs = "--cli-lang="
	suggests = complete.completeSysParamValues(command)
	assert.Len(t, suggests, 2)
	assert.Equal(t, `--cli-lang="cn"`, suggests[0].Text)
	assert.Equal(t, `--cli-lang="en"`, suggests[1].Text)

	complete.CurrentArgs = "--cli-custom="
	suggests = complete.completeSysParamValues(command)
	assert.Len(t, suggests, 2)
	assert.Equal(t, `--cli-custom="false"`, suggests[0].Text)
	assert.Equal(t, `--cli-custom="true"`, suggests[1].Text)

	tempInteractive := util.InteractiveMode
	util.InteractiveMode = true
	command.Service = model.ConfigureOperate
	command.Operation = config.SetOperation
	suggests = complete.completeSysParamValues(command)
	assert.Len(t, suggests, 1)
	assert.Equal(t, `--cli-custom="false"`, suggests[0].Text)
	util.InteractiveMode = tempInteractive
}

func TestServiceAutoComplete_Service_Is_Nil(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.SetAutoComplete(true)
	complete := &Complete{Args: []string{model.LogOperate, config.SetOperation}}
	ctx.Command.Operation = config.SetOperation
	suggest := complete.serviceAutoComplete(ctx)
	assert.Len(t, suggest, 0)
}

func TestServiceAutoComplete(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = model.LogOperate
	ctx.Command.Operation = config.SetOperation
	complete := &Complete{Args: []string{model.LogOperate, config.SetOperation}}
	suggest := complete.serviceAutoComplete(ctx)
	assert.Len(t, suggest, 4)

	complete.CurrentArgs = "--max-"
	ctx.InputParams = common.InputParams{
		config.Level:                 &common.InputParam{Value: "info", HasParsed: true},
		util.ParamPrefix + util.Help: &common.InputParam{Value: util.NullString, HasParsed: true}}
	ctx.Command.SetHelp(true)
	suggest = complete.serviceAutoComplete(ctx)
	assert.Len(t, suggest, 0)
	ctx.Command.SetHelp(false)
	ctx.InputParams = common.InputParams{
		config.Level:                  &common.InputParam{Value: "info", HasParsed: true},
		config.MaxFileNum:             &common.InputParam{Value: "ss", HasParsed: true},
		util.ParamPrefix + util.Debug: &common.InputParam{Value: util.NullString, HasParsed: true}}
	suggest = complete.serviceAutoComplete(ctx)
	assert.Len(t, suggest, 2)

	complete.CurrentArgs = "d"
	ctx.InputParams = common.InputParams{
		util.ParamYes:                 &common.InputParam{Value: util.NullString, HasParsed: true},
		util.ParamPrefix + util.Debug: &common.InputParam{Value: util.NullString, HasParsed: true}}
	ctx.Command.Service = model.LogOperate
	ctx.Command.Operation = util.NullString
	suggest = complete.serviceAutoComplete(ctx)
	assert.Len(t, suggest, 2)

	complete.CurrentArgs = "--c"
	ctx.InputParams = common.InputParams{
		util.ParamYes:    &common.InputParam{Value: util.NullString, HasParsed: true},
		util.Debug:       &common.InputParam{Value: util.NullString, HasParsed: true},
		model.ParamClear: &common.InputParam{Value: util.NullString, HasParsed: true}}
	suggest = complete.serviceAutoComplete(ctx)
	assert.Len(t, suggest, 0)
}

func TestIsTheSameParam(t *testing.T) {
	inputParam := "--hElp"
	paramKey, _ := model.GetParamDetail(inputParam)
	equal := isTheSameParam(paramKey, util.Help)
	assert.True(t, equal)

	inputParam = "--help=cc"
	paramKey, _ = model.GetParamDetail(inputParam)
	equal = isTheSameParam(paramKey, util.Help)
	assert.False(t, equal)

	inputParam = "-Y"
	paramKey, _ = model.GetParamDetail(inputParam)
	equal = isTheSameParam(paramKey, util.ParamYes)
	assert.True(t, equal)

	inputParam = "--cli-region=rr"
	paramKey, _ = model.GetParamDetail(inputParam)
	equal = isTheSameParam(paramKey, config.CliRegion)
	assert.True(t, equal)

	inputParam = "--Region=rr"
	paramKey, _ = model.GetParamDetail(inputParam)
	equal = isTheSameParam(paramKey, config.CliRegion)
	assert.False(t, equal)
}

func TestBuildSysParamValueSuggest(t *testing.T) {
	conf := &config.Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	suggests, matched := buildSysParamValueSuggest(conf, config.CliProfile, true)
	assert.Len(t, suggests, 0)
	assert.True(t, matched)

	for _, boolValue := range []bool{true, false} {
		for _, param := range []string{config.CliLang, util.CliOutputNum, config.CliSkipSecureVerify,
			config.CliOutput, config.CliMode, config.Level} {
			suggests, matched = buildSysParamValueSuggest(conf, param, boolValue)
			assert.True(t, matched)
			sysParamValue := config.SystemParamValue[param]
			if param == config.CliMode {
				assert.Len(t, suggests, len(config.GetShowModeList()))
			} else {
				assert.Len(t, suggests, len(sysParamValue()))
			}
		}
		for _, param := range []string{"hElp", config.LangOldParam, "Lang"} {
			suggests, matched = buildSysParamValueSuggest(conf, param, boolValue)
			assert.False(t, matched)
			assert.Len(t, suggests, 0)
		}
		suggests, matched = buildSysParamValueSuggest(conf, config.CliCustom, boolValue)
		assert.True(t, matched)
		if boolValue {
			assert.Len(t, suggests, 1)
		} else {
			systemParamValueFunc, ok := config.SystemParamValue[config.CliCustom]
			assert.True(t, ok)
			if ok {
				assert.Len(t, suggests, len(systemParamValueFunc()))
			}
		}
	}
}

func TestCompleteProjectID(t *testing.T) {
	tmpInteractiveMode := util.InteractiveMode
	util.InteractiveMode = false
	param := common.InnerParam{Name: []string{model.ApiParamProjectId}, Position: model.ParamPositionPath}
	completed := completeProjectID("CodeArts", param)
	assert.False(t, completed)

	completed = completeProjectID("Test", param)
	assert.False(t, completed)

	param.Name = []string{util.ParamPrefix + config.CliProjectId}
	completed = completeProjectID("Test", param)
	assert.False(t, completed)

	param.Name = []string{model.ApiParamProjectId}
	param.Position = string(model.Query)
	completed = completeProjectID("Test", param)
	assert.False(t, completed)

	util.InteractiveMode = true
	param.Name = []string{model.ApiParamProjectId}
	param.Position = string(model.Path)
	completed = completeProjectID("CodeArts", param)
	assert.False(t, completed)

	completed = completeProjectID("Test", param)
	assert.True(t, completed)
	util.InteractiveMode = tmpInteractiveMode
}

func TestCompleteProjectIDValue(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams[config.CliProfile] = &common.InputParam{Value: "test", HasParsed: true}
	regionValue := &common.InputParam{Value: "br-iaas-odin1", HasParsed: true}
	suggests := completeProjectIDValue(ctx, regionValue)
	assert.Len(t, suggests, 0)

	ctx.InputParams = common.InputParams{
		config.CliAccessKey: &common.InputParam{Value: "testAK", HasParsed: true},
		config.CliSecretKey: &common.InputParam{Value: "testSK", HasParsed: true},
	}
	suggests = completeProjectIDValue(ctx, regionValue)
	assert.Len(t, suggests, 0)
}

func TestBuildPromptProjectIdProfile(t *testing.T) {
	regionValue := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = common.InputParams{
		config.CliSecretKey:     &common.InputParam{Value: "testSK", HasParsed: true},
		config.CliAccessKey:     &common.InputParam{Value: "testAK", HasParsed: true},
		config.CliMode:          &common.InputParam{Value: "token", HasParsed: true},
		config.CliUserName:      &common.InputParam{Value: "testUsername", HasParsed: true},
		config.UserNameOldParam: &common.InputParam{Value: "testName", HasParsed: true},
		config.CliPassword:      &common.InputParam{Value: "testPassword", HasParsed: true},
	}
	err = buildPromptProjectIdProfile(ctx, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_NOT_MATCH_OTHER_AUTH_PARAMS_ERROR,
		string(common.AkSk), config.CliMode, string(common.AkSk))))

	delete(ctx.InputParams, config.CliMode)
	err = buildPromptProjectIdProfile(ctx, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, common.AkSk, ctx.Command.Profile.AuthMode)

	ctx.InputParams[config.CliProfile] = &common.InputParam{Value: `"testProfile"`, HasParsed: true}
	err = buildPromptProjectIdProfile(ctx, regionValue)
	assert.Nil(t, err)
	assert.Equal(t, common.AkSk, ctx.Command.Profile.AuthMode)
}

func TestBuildCtxParam(t *testing.T) {
	getProjectIdCtx := model.NewContext()
	ctx := model.NewContext()
	ctx.InputParams = common.InputParams{
		config.AccessKeyOldParam: &common.InputParam{Value: "testAK1", HasParsed: true},
		config.CliAccessKey:      &common.InputParam{Value: "testAK2", HasParsed: true},
		config.CliMode:           &common.InputParam{Value: "testMode", HasParsed: true},
	}
	err := buildCtxParam(ctx, getProjectIdCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, getProjectIdCtx.Options, 1)
	assert.Len(t, getProjectIdCtx.AuthParams, 1)

	getProjectIdCtx.AuthParams = common.InputParams{}
	getProjectIdCtx.Options = common.InputParams{}
	ctx.InputParams = common.InputParams{
		config.SecretKeyOldParam: &common.InputParam{Value: "testSK", HasParsed: true},
		config.CliAccessKey:      &common.InputParam{Value: "testAK", HasParsed: true},
		config.CliMode:           &common.InputParam{Value: "testMode", HasParsed: true},
		config.ProfileOldParam:   &common.InputParam{Value: "testProfile", HasParsed: true},
		config.CliUserName:       &common.InputParam{Value: "testUsername", HasParsed: true},
		config.UserNameOldParam:  &common.InputParam{Value: "testName", HasParsed: true},
	}
	err = buildCtxParam(ctx, getProjectIdCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, getProjectIdCtx.Options, 2)
	assert.Len(t, getProjectIdCtx.AuthParams, 3)
}

func TestGetServiceRegions(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "ECS"
	var regions []string
	regions, err = getServiceRegions(ctx.Command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	// 真实嵌入数据下 ECS 支持全部可用区域
	assert.GreaterOrEqual(t, len(regions), 2)
	assert.Contains(t, regions, "cn-north-4")
	assert.Contains(t, regions, "cn-north-1")
}

func TestProjectIdIsPrompted(t *testing.T) {
	tmpProjectIDs := promptProjectIDs
	promptProjectIDs = map[string]string{}
	params := common.InputParams{
		model.ApiParamProjectId: &common.InputParam{Value: `"sss"`, HasParsed: true}}
	hasPrompted := projectIdIsPrompted(params)
	assert.Equal(t, util.NullString, hasPrompted)

	hasPrompted = projectIdIsPrompted(common.InputParams{})
	assert.Equal(t, util.NullString, hasPrompted)

	promptProjectIDs["sss"] = "test"
	hasPrompted = projectIdIsPrompted(params)
	assert.Equal(t, "test", hasPrompted)

	params[model.ApiParamProjectId] = &common.InputParam{Value: "sss", HasParsed: true}
	hasPrompted = projectIdIsPrompted(params)
	assert.Equal(t, "test", hasPrompted)

	params[model.ApiParamProjectId] = &common.InputParam{Value: "test", HasParsed: true}
	hasPrompted = projectIdIsPrompted(params)
	assert.Equal(t, util.NullString, hasPrompted)

	hasPrompted = projectIdIsPrompted(common.InputParams{})
	assert.Equal(t, util.NullString, hasPrompted)
	assert.Len(t, promptProjectIDs, 0)
	promptProjectIDs = tmpProjectIDs
}

func TestPrintAutoComplete(t *testing.T) {
	PrintAutoComplete(write, []prompt.Suggest{}, "sup")
	assert.Equal(t, util.NullString, write.String())
	suggests := []prompt.Suggest{{Text: "suggest", Description: "testA"}, {Text: "text", Description: "testB"}}
	PrintAutoComplete(write, suggests, "sup")
	assert.Equal(t, util.NullString, write.String())
	PrintAutoComplete(write, suggests, "sug")
	assert.Equal(t, "suggest\n", write.String())
	write.Reset()
	PrintAutoComplete(write, suggests, "te")
	assert.Equal(t, "text\n", write.String())
	write.Reset()
	suggests = []prompt.Suggest{{Text: `--cli-mode="AKSK"`, Description: "testA"},
		{Text: `--cli-mode="token"`, Description: "testB"}}
	PrintAutoComplete(write, suggests, "--cli-mode=")
	assert.Equal(t, `"AKSK"`+util.NewlineSeparator+`"token"`+util.NewlineSeparator, write.String())
	write.Reset()
}

func TestPrintAutoCompleteForToolKit(t *testing.T) {
	PrintAutoCompleteForToolKit(write, []prompt.Suggest{}, "sup")
	assert.Equal(t, util.NullString, write.String())
	suggests := []prompt.Suggest{{Text: "suggest", Description: "testA"}, {Text: "text", Description: "testB"}}
	PrintAutoCompleteForToolKit(write, suggests, "sup")
	assert.Equal(t, "null\n", write.String())
	write.Reset()
	PrintAutoCompleteForToolKit(write, suggests, "sug")
	assert.Equal(t, `[{"Text":"suggest","Description":"testA"}]`+util.NewlineSeparator, write.String())
	write.Reset()
	PrintAutoCompleteForToolKit(write, suggests, "te")
	assert.Equal(t, `[{"Text":"text","Description":"testB"}]`+util.NewlineSeparator, write.String())
	suggests = []prompt.Suggest{{Text: `--cli-mode="AKSK"`, Description: "testA"}, {Text: `--cli-mode="token"`, Description: "testB"}}
	write.Reset()
	PrintAutoCompleteForToolKit(write, suggests, "--cli-mode=")
	assert.Equal(t, `[{"Text":"\"AKSK\"","Description":"testA"},{"Text":"\"token\"","Description":"testB"}]`+util.NewlineSeparator, write.String())
	write.Reset()
}

func TestIsProfileFieldRequired(t *testing.T) {
	command := model.NewCommand()
	command.Service = model.ConfigureOperate
	command.Operation = config.DeleteOperation
	result := isProfileFieldRequired(command)
	assert.True(t, result)
	command.Operation = config.ShowOperation
	result = isProfileFieldRequired(command)
	assert.False(t, result)
}

func TestNeedSkpCustomFlagParam(t *testing.T) {
	command := model.NewCommand()
	command.Service = model.ConfigureOperate
	command.Operation = config.DeleteOperation
	result := needSkpCustomFlagParam(command)
	assert.False(t, result)
	command.Operation = config.SetOperation
	tempInteractive := util.InteractiveMode
	util.InteractiveMode = true
	result = needSkpCustomFlagParam(command)
	assert.True(t, result)
	util.InteractiveMode = tempInteractive
}

func TestCompleteUpdateParam(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = model.UpdateOperate
	complete := &Complete{Args: []string{model.UpdateOperate}}
	suggest := complete.completeUpdateParam(ctx)
	assert.Len(t, suggest, 4)
	assert.Contains(t, suggest, prompt.Suggest{Text: util.ParamPrefix + config.CliSkipSecureVerify,
		Description: util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(config.BoolValueList))})
	ctx.InputParams = common.InputParams{config.CliMode: &common.InputParam{Value: util.NullString, IsCustom: false}}
	suggest = complete.completeUpdateParam(ctx)
	assert.Len(t, suggest, 0)
	ctx.InputParams = common.InputParams{}
	complete.CurrentArgs = util.ParamPrefix + config.CliSkipSecureVerify + util.EqualSign
	suggest = complete.completeUpdateParam(ctx)
	assert.Len(t, suggest, 2)
	assert.Contains(t, suggest, prompt.Suggest{Text: util.ParamPrefix + config.CliSkipSecureVerify + util.EqualSign + `"true"`})
}

func TestWithCliFirst(t *testing.T) {
	target := withCliFirst(config.LangOldParam)
	assert.Equal(t, config.CliLang, target)
	target = withCliFirst(util.ParamYes)
	assert.Equal(t, util.ParamYes, target)
	target = withCliFirst(config.CliAgName)
	assert.Equal(t, config.CliAgName, target)
}
