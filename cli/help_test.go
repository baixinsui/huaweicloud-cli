// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"bytes"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestOptionHelpWithTrueParam(t *testing.T) {
	optionHelp(write, true)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), util.Help)
		assert.NotContains(t, write.String(), config.CliWarning)
		assert.Contains(t, write.String(), config.CliUserName)
		assert.Contains(t, write.String(), config.CliXAuthToken)
		assert.Contains(t, write.String(), config.CliAgName)
	}
	assert.Contains(t, write.String(), util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(config.BoolValueList)))
	assert.NotContains(t, write.String(), util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(config.BoolValueList)))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_USERNAME_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS))
	write.Reset()

	optionHelp(write, true)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), util.Help)
		assert.NotContains(t, write.String(), config.CliWarning)
		assert.Contains(t, write.String(), config.CliUserName)
		assert.Contains(t, write.String(), config.CliXAuthToken)
		assert.Contains(t, write.String(), config.CliAgName)
	}
	assert.Contains(t, write.String(), util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(config.BoolValueList)))
	assert.NotContains(t, write.String(), util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(config.BoolValueList)))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_USERNAME_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS))
	write.Reset()
}

func TestOptionHelpWithFalseParam(t *testing.T) {
	optionHelp(write, false)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_COMMON_OPTIONS_TIPS))
	if !util.IsWindows() {
		assert.Contains(t, write.String(), util.Help)
		assert.Contains(t, write.String(), util.Debug)
		assert.Contains(t, write.String(), config.Interactive)
		assert.NotContains(t, write.String(), util.GetMessage(util.MSG_ACCESSKEY_USAGE_TIPS))
	}
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_HELP_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_DEBUG_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_INTERACTIVE_USAGE_TIPS))
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_ACCESSKEY_USAGE_TIPS))
	write.Reset()
}

func TestDisplayAvailableServices(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = common.InputParams{
		config.CliReadTimeout:    &common.InputParam{Value: "5", HasParsed: true},
		config.CliConnectTimeout: &common.InputParam{Value: "2", HasParsed: true},
	}
	ctx.Write = write
	displayAvailableServices(ctx)
	assert.Contains(t, write.String(), "IoTDA")
	assert.Contains(t, write.String(), "ELB")
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestGetSysParams(t *testing.T) {
	params := getSysParams()
	assert.Equal(t, 34, len(params))
	assert.Contains(t, params, "cli-username")
	assert.Contains(t, params, "cli-x-project-id")
	assert.Contains(t, params, util.Version)

	params = getSysParams()
	assert.Equal(t, 34, len(params))
	assert.Contains(t, params, "cli-username")
	assert.Contains(t, params, "cli-x-project-id")
}

func TestSystemHelp(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = common.InputParams{
		config.CliReadTimeout:    &common.InputParam{Value: "5", HasParsed: true},
		config.CliConnectTimeout: &common.InputParam{Value: "2", HasParsed: true},
	}
	ctx.Command.SetHelp(false)
	ctx.Write = write
	util.SetCliName()
	SystemHelp(ctx)
	assert.Contains(t, write.String(), util.CliShortName+" [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]")
	assert.Contains(t, write.String(), util.CliShortName+" ECS NovaListServers --cli-region=xxx")
	assert.Contains(t, write.String(), "VPC")
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_VERSION_USAGE_TIPS))
	if !util.IsWindows() {
		assert.Contains(t, write.String(), util.ParamPrefix+util.Version)
		assert.Contains(t, write.String(), "configure | update | version | auto-complete | log | template")
		assert.Contains(t, write.String(), util.GetMessageWithThreeParam(util.MSG_CLI_HELP_TIPS, util.CliShortName, util.CliFullName, util.CliShortName))
		assert.Contains(t, write.String(), util.GetMessageWithOneParam(util.MSG_GET_MORE_INFORMATION_TIPS, util.GetSupportUrl(util.HomeSupport)))
	}
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.SetHelp(true)
	SystemHelp(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "ECS")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "VPC")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.GetMessage(util.MSG_VERSION_USAGE_TIPS))
	if !util.IsWindows() {
		assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), util.ParamPrefix+util.Version)
	}
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestHasEndSymbol(t *testing.T) {
	assert.False(t, hasEndSymbol("test"))
	assert.True(t, hasEndSymbol("test."))
	assert.True(t, hasEndSymbol("test。"))
}

func TestGetUsage(t *testing.T) {
	param := common.InnerParam{Usage: "校验query中枚举适配的参数", Name: []string{"mountain"}, ParamType: "string"}
	symbol := "。"
	result := getUsage(param, "Test", symbol)
	assert.Equal(t, "校验query中枚举适配的参数。", result)

	param = common.InnerParam{Usage: "项目ID", Name: []string{model.ApiParamProjectId}, ParamType: "string"}
	result = getUsage(param, "Test", symbol)
	assert.Equal(t, "项目ID。", result)

	param.Position = string(model.Path)
	result = getUsage(param, "Test", symbol)
	assert.Equal(t, "项目ID。"+util.GetMessage(util.MSG_PROJECT_ID_TIPS), result)

	param = common.InnerParam{Usage: "项目ID", Name: []string{model.ApiParamProjectId}, ParamType: "string"}
	result = getUsage(param, "CodeArts", symbol)
	assert.Equal(t, "项目ID。", result)

	param = common.InnerParam{Usage: "仅适用于SQL Server引擎,当有此参数时表示支持局部恢复和重命名恢复,恢复数据以局部恢复为主",
		Name: []string{"restore_point", "database_name", util.ParamObject}, ParamType: "object"}
	result = getUsage(param, "Test", symbol)
	assert.Equal(t, param.Usage+"。"+util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIPS, "restore_point.database_name."+objectParamPlaceholder+"1"), result)

	param = common.InnerParam{Usage: "计费模式。\n\n取值范围:\n\n- prePaid:预付费,即包年/包月。\n- postPaid:后付费,即按需付费",
		Name: []string{"charge_info", "charge_mode"}, ParamType: "string", EnumValue: []interface{}{"prePaid", "postPaid"}}
	result = getUsage(param, "Test", symbol)
	expect := "计费模式。\n    取值范围:\n    - prePaid:预付费,即包年/包月。\n    - postPaid:后付费,即按需付费"
	assert.Equal(t, expect, result)

	param = common.InnerParam{Usage: "项目Id。\n\n32位\n\n必填参数。\n-", Name: []string{config.ProjectIdOldParam}, ParamType: "string"}
	result = getUsage(param, "Test", symbol)
	expect = "项目Id。\n    32位\n    必填参数。\n    -。" + util.GetMessage(util.MSG_PROJECT_ID_TIPS)
	assert.Equal(t, expect, result)
}

func TestAdditionalInfoForUsage(t *testing.T) {
	param := common.InnerParam{
		Usage:     "计费模式。\n\n取值范围:\n\n- prePaid:预付费,即包年/包月。\n- postPaid:后付费,即按需付费",
		Name:      []string{"charge_info", "charge_mode", util.ParamArray},
		ParamType: "string",
		EnumValue: []interface{}{"prePaid", "postPaid"},
	}
	// 枚举不再由 additionalInfoForUsage 输出,仅输出对象/数组格式提示
	result := additionalInfoForUsage(param)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIPS, "charge_info.charge_mode.1"), result)

	param.EnumValue = []interface{}{'t'}
	result = additionalInfoForUsage(param)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIPS, "charge_info.charge_mode.1"), result)
}

func TestGetRequired(t *testing.T) {
	param := common.InnerParam{Required: false}
	result := getRequired(param)
	assert.Equal(t, "optional", result)

	param.Required = true
	result = getRequired(param)
	assert.Equal(t, "required", result)
}

func TestGetConstraints(t *testing.T) {
	oldLang := util.MsgLang
	util.MsgLang = util.LangEn
	defer func() { util.MsgLang = oldLang }()
	// string: 长度/Pattern/EnumValue;不输出数值约束(避免元数据默认 0 误判)
	param := common.InnerParam{ParamType: string(model.StringType)}
	assert.Equal(t, util.NullString, getConstraints(param))

	param.MinLength = 12
	param.MaxLength = 12
	assert.Equal(t, " Value constraints: MinLength:12 MaxLength:12", getConstraints(param))

	param.Pattern = "^d-[0-9a-f]{10}$"
	assert.Equal(t, " Value constraints: MinLength:12 MaxLength:12 Pattern:^d-[0-9a-f]{10}$", getConstraints(param))

	param = common.InnerParam{ParamType: string(model.StringType), Pattern: "^d-[0-9a-f]{10}$"}
	assert.Equal(t, " Value constraints: Pattern:^d-[0-9a-f]{10}$", getConstraints(param))

	param = common.InnerParam{ParamType: string(model.StringType),
		EnumValue: []interface{}{"prePaid", "postPaid"}}
	assert.Equal(t, " Value constraints: EnumValue:[prePaid|postPaid]", getConstraints(param))

	// string: 有EnumValue时不输出MinLength/MaxLength/Pattern(与check.go校验一致:有enum直接return)
	param = common.InnerParam{ParamType: string(model.StringType),
		MinLength: 12, MaxLength: 32, Pattern: "^test$",
		EnumValue: []interface{}{"prePaid", "postPaid"}}
	assert.Equal(t, " Value constraints: EnumValue:[prePaid|postPaid]", getConstraints(param))

	// integer/number/float: 范围/EnumValue
	param = common.InnerParam{ParamType: string(model.IntegerType), Minimum: 0, Maximum: 100}
	assert.Equal(t, " Value constraints: Minimum:0 Maximum:100", getConstraints(param))

	// integer/number/float: 转换工具填充的未定义哨兵值不输出
	param = common.InnerParam{ParamType: string(model.IntegerType),
		Minimum: float64(math.MinInt64), Maximum: float64(math.MaxInt64)}
	assert.Equal(t, util.NullString, getConstraints(param))

	param = common.InnerParam{ParamType: string(model.IntegerType), Format: "int32",
		Minimum: float64(math.MinInt32), Maximum: float64(math.MaxInt32)}
	assert.Equal(t, util.NullString, getConstraints(param))

	param = common.InnerParam{ParamType: string(model.NumberType),
		Minimum: -math.MaxFloat64, Maximum: math.MaxFloat64}
	assert.Equal(t, util.NullString, getConstraints(param))

	// integer: 有EnumValue时不输出Minimum/Maximum(与check.go校验一致:有enum直接return)
	param = common.InnerParam{ParamType: string(model.IntegerType),
		Minimum: 0, Maximum: 100,
		EnumValue: []interface{}{"1", "2", "3"}}
	assert.Equal(t, " Value constraints: EnumValue:[1|2|3]", getConstraints(param))

	// array<string>: MinItems/MaxItems + 内层MinLength/MaxLength/EnumValue
	param = common.InnerParam{ParamType: string(model.ArrayStringType), MinItems: 1, MaxItems: 10}
	assert.Equal(t, " Value constraints: MinItems:1 MaxItems:10", getConstraints(param))

	param = common.InnerParam{ParamType: string(model.ArrayStringType),
		MinItems: 1, MaxItems: 10, MinLength: 32, MaxLength: 32}
	assert.Equal(t, " Value constraints: MinItems:1 MaxItems:10 MinLength:32 MaxLength:32", getConstraints(param))

	param = common.InnerParam{ParamType: string(model.ArrayStringType),
		MinItems: 1, MaxItems: 10,
		EnumValue: []interface{}{"assume_role"}}
	assert.Equal(t, " Value constraints: MinItems:1 MaxItems:10 EnumValue:[assume_role]", getConstraints(param))

	// array<string>: 有EnumValue时不输出内层MinLength/MaxLength(与check.go校验一致)
	param = common.InnerParam{ParamType: string(model.ArrayStringType),
		MinItems: 1, MaxItems: 10, MinLength: 32, MaxLength: 32,
		EnumValue: []interface{}{"assume_role"}}
	assert.Equal(t, " Value constraints: MinItems:1 MaxItems:10 EnumValue:[assume_role]", getConstraints(param))

	// array<integer>: MinItems/MaxItems + 内层Minimum/Maximum/EnumValue
	param = common.InnerParam{ParamType: string(model.ArrayType) + "<integer>",
		MinItems: 1, MaxItems: 10, Minimum: 1, Maximum: 100}
	assert.Equal(t, " Value constraints: MinItems:1 MaxItems:10 Minimum:1 Maximum:100", getConstraints(param))

	param = common.InnerParam{ParamType: string(model.ArrayType) + "<integer>",
		MinItems: 1, MaxItems: 10,
		EnumValue: []interface{}{"1", "2"}}
	assert.Equal(t, " Value constraints: MinItems:1 MaxItems:10 EnumValue:[1|2]", getConstraints(param))

	// array<integer>: 有EnumValue时不输出内层Minimum/Maximum(与check.go校验一致)
	param = common.InnerParam{ParamType: string(model.ArrayType) + "<integer>",
		MinItems: 1, MaxItems: 10, Minimum: 1, Maximum: 100,
		EnumValue: []interface{}{"1", "2"}}
	assert.Equal(t, " Value constraints: MinItems:1 MaxItems:10 EnumValue:[1|2]", getConstraints(param))

	// 非对应类型不输出残留约束(如 boolean 上的数值字段)
	param = common.InnerParam{ParamType: string(model.BooleanType), Minimum: 0, Maximum: 100}
	assert.Equal(t, util.NullString, getConstraints(param))

	// 中文环境下约束标签走字典
	util.MsgLang = util.LangCn
	param = common.InnerParam{ParamType: string(model.IntegerType), Minimum: 0, Maximum: 100}
	assert.Equal(t, " 取值约束: 最小值:0 最大值:100", getConstraints(param))
	param = common.InnerParam{ParamType: string(model.ArrayType) + "<integer>", MinItems: 1, MaxItems: 10,
		Minimum: float64(math.MinInt64), Maximum: float64(math.MaxInt64)}
	assert.Equal(t, " 取值约束: 最小项数:1 最大项数:10", getConstraints(param))
	param = common.InnerParam{ParamType: string(model.StringType), MinLength: 12, MaxLength: 12, Pattern: "^d$"}
	assert.Equal(t, " 取值约束: 最小长度:12 最大长度:12 正则:^d$", getConstraints(param))
	param = common.InnerParam{ParamType: string(model.StringType), EnumValue: []interface{}{"x", "y"}}
	assert.Equal(t, " 取值约束: 枚举值:[x|y]", getConstraints(param))
}

func TestGetRegionOrProjectUsage(t *testing.T) {
	result := getRegionOrProjectUsage(config.CliProjectId)
	assert.Equal(t, util.GetMessage(util.MSG_PROJECT_ID_TIPS), result)

	result = getRegionOrProjectUsage(config.CliRegion)
	assert.Equal(t, util.GetMessage(util.MSG_REGION_ID_TIPS), result)
}

func TestAssociationService(t *testing.T) {
	operationList := &model.OperationList{
		ApiList: map[string]model.OperationDefinition{
			"AddCorpPattern":   {Name: "AddCorpPattern", Suggests: map[string]string{"v1": "AddCorpPattern"}},
			"AddFacesByBase64": {Name: "AddFacesByBase64", Suggests: map[string]string{"v2": "AddFacesByBase64"}}}}
	command := model.NewCommand()
	command.Service = "HWCloudCliTest"
	command.Operation = "Add"
	command.IsMultipleVersion = true
	AssociationService(write, command, operationList)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "AddCorpPattern")
		assert.Contains(t, write.String(), "AddFacesByBase64")
	}
	write.Reset()

	command.IsMultipleVersion = false
	AssociationService(write, command, operationList)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "AddCorpPattern")
		assert.Contains(t, write.String(), "AddFacesByBase64")
	}
	write.Reset()

	operationList.ApiList = map[string]model.OperationDefinition{
		"ShowStoneMetadataFile/v2": {Name: "ShowStoneMetadataFile", Suggests: map[string]string{"v2": "ShowStoneMetadataFile"}},
		"ShowStoneMetadataFile/v1": {Name: "ShowStoneMetadataFile", Suggests: map[string]string{"v1": "ShowStoneMetadataFile"}}}
	command.Operation = "ShowStone"
	command.IsMultipleVersion = true
	AssociationService(write, command, operationList)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "ShowStoneMetadataFile/v1")
		assert.Contains(t, write.String(), "ShowStoneMetadataFile/v2")
	}
	write.Reset()
}

func TestCommandPrintHelpInfo(t *testing.T) {
	year := strconv.Itoa(time.Now().Year())
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	printHelpInfo(ctx.Command, write)
	assert.Contains(t, write.String(), "Copyright (c) "+year+" Huawei Technologies Co., Ltd.")
	write.Reset()

	ctx.Command.Service = "testNotExistService"
	printHelpInfo(ctx.Command, write)
	assert.Contains(t, write.String(), "\n"+util.CliFullName+" ("+util.CliVersion+") - Copyright (c) "+year+" Huawei Technologies Co., Ltd.")
	expect := "\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  " + util.CliShortName + " testNotExistService <operation> " +
		"--param1=value1 --param2=value2 ...\n\n" + util.GetMessage(util.MSG_SERVICE_TIPS) + "\n  testNotExistService\n\n"
	assert.Contains(t, write.String(), expect)
	write.Reset()
}
