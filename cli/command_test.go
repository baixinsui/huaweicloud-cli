// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

var write = new(bytes.Buffer)

func TestCommand(t *testing.T) {
	logConfig := util.NewDefaultLogger(common.GetLogPath())
	util.NewCliLogger(logConfig)
	serviceCmd := []string{util.CliShortName, "ECS", "ListServersDetails", "--region=cn-north-4", util.ParamPrefix + util.Help}
	command, _, err := getAndConstructCommandForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	printHelpInfo(command, write)
	assert.Contains(t, write.String(), "--limit")
	assert.Contains(t, write.String(), "--offset")
	write.Reset()

	serviceCmd = []string{util.CliShortName, "ECS", "CreateServers",
		util.ParamPrefix + config.AccessKeyOldParam + util.EqualSign + "TESTACCESSKEYIDVALUE",
		util.ParamPrefix + config.SecretKeyOldParam + util.EqualSign + "testSecretAccessKeyIdValueOfNormalLength",
		util.ParamPrefix + config.CliRegion + util.EqualSign + "cn-north-4",
		util.ParamPrefix + model.ApiParamProjectId + util.EqualSign + "testProjectIdValueOfNormalLength",
		util.ParamPrefix + "server.flavorRef" + util.EqualSign + "testFlavor",
		util.ParamPrefix + "server.imageRef" + util.EqualSign + "testImage",
		util.ParamPrefix + "server.name" + util.EqualSign + "testServer",
		util.ParamPrefix + "server.root_volume.volumetype" + util.EqualSign + "SSD",
		util.ParamPrefix + "server.vpcid" + util.EqualSign + "testVpcId"}
	context, region, err := getContextForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.NullString, context.DebugRequest.Path)
	execute(context, region)
	assert.Equal(t, "/v1.1/testProjectIdValueOfNormalLength/cloudservers", context.DebugRequest.Path)
	// execute 流程中 IAM 请求失败时错误响应会写入共享的全局 write buffer,需清理避免污染后续测试断言
	write.Reset()
}

func getContextForTest(serviceCmd []string) (*model.Context, *common.InputParam, error) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	testParams, err := buildInputParamMapAndCommand(ctx.Command, serviceCmd)
	if err != nil {
		return ctx, &common.InputParam{}, err
	}
	ctx.InputParams = testParams
	// 多版本服务的operation需要携带版本号,此时需标记IsMultipleVersion,以便读取带版本号的yaml文件
	if strings.Contains(ctx.Command.Operation, util.RefSeparator) {
		ctx.Command.IsMultipleVersion = true
	}
	region, err := constructCommand(ctx)
	if err != nil {
		return ctx, region, err
	}
	ctx.Write = write
	err = BuildCLIContext(ctx, region)
	return ctx, region, err
}

func buildCommandForTest() (*model.Command, error) {
	ctx, err := prepareContextForTest(&config.Profile{AccessKeyId: "testak", SecretAccessKey: "testsk", Region: "cn-north-7"})
	if err != nil {
		return nil, err
	}
	return ctx.Command, nil
}

func TestPrintServiceUsage(t *testing.T) {
	printServiceUsage("HWCloudCliTest", write)
	assert.Equal(t, util.GetMessage(util.MSG_USAGE_TIPS)+"\n  "+util.CliShortName+" HWCloudCliTest <operation> --param1=value1 --param2=value2 ...\n\n", write.String())
	write.Reset()
}

func TestPrintServiceInfo(t *testing.T) {
	printServiceInfo("HWCloudCliTest", write)
	assert.Equal(t, util.GetMessage(util.MSG_SERVICE_TIPS)+"\n  HWCloudCliTest\n\n", write.String())
	write.Reset()
}

func TestPrintServiceOperations(t *testing.T) {
	testCommand, err := buildCommandForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testCommand.Service = "ecs"
	printServiceOperations(testCommand, write)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "CreateServers")
		assert.Contains(t, write.String(), "ListServersDetails")
	}
	write.Reset()
}

func TestPrintServiceRegions(t *testing.T) {
	testCommand, err := buildCommandForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testCommand.Service = "ecs"
	printServiceRegions(testCommand, write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_AVAILABLE_REGIONS_TIPS))
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "cn-north-4")
	}
	write.Reset()
}

func TestPrintServiceRegions_Error(t *testing.T) {
	testCommand, err := buildCommandForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testCommand.Service = "NotExistService"
	printServiceRegions(testCommand, write)
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_AVAILABLE_REGIONS_TIPS))
	write.Reset()
}

func TestGetParamMessage(t *testing.T) {
	operationList := &model.OperationList{
		IsMultiple: true,
		ApiList: map[string]model.OperationDefinition{
			"get/v1":    {Name: "get", Suggests: map[string]string{"v1": "get"}},
			"get/v2":    {Name: "get", Suggests: map[string]string{"v2": "get"}},
			"delete/v1": {Name: "delete", Suggests: map[string]string{"v1": "delete"}},
			"delete/v2": {Name: "delete", Suggests: map[string]string{"v2": "delete"}},
			"post/v1":   {Name: "post", Suggests: map[string]string{"v1": "post"}}}}

	result := getParamMessage(operationList)
	expected := []string{
		"delete/v1",
		"delete/v2",
		"get/v1",
		"get/v2",
		"post/v1",
	}
	assert.Equal(t, expected, result)

	// 单版本服务：ApiList 以 operation 名为 key
	operationList = &model.OperationList{
		IsMultiple: false,
		ApiList: map[string]model.OperationDefinition{
			"delete": {Name: "delete", Suggests: map[string]string{"": "delete"}},
			"get":    {Name: "get", Suggests: map[string]string{"": "get"}},
			"post":   {Name: "post", Suggests: map[string]string{"": "post"}},
		}}
	result = getParamMessage(operationList)
	expected = []string{"delete", "get", "post"}
	assert.Equal(t, expected, result)
}

func TestGetParamSuggests(t *testing.T) {
	operationList := &model.OperationList{
		IsMultiple: true,
		ApiList: map[string]model.OperationDefinition{
			"get/v1":    {Name: "get", Suggests: map[string]string{"v1": "get"}},
			"get/v2":    {Name: "get", Suggests: map[string]string{"v2": "get"}},
			"delete/v2": {Name: "delete", Suggests: map[string]string{"v2": "delete v2 function"}},
			"delete/v1": {Name: "delete", Suggests: map[string]string{"v1": "delete v1 function"}},
			"post/v1":   {Name: "post", Suggests: map[string]string{"v1": "post v1 function"}},
		},
	}

	result := getParamSuggests(operationList)
	expected := []prompt.Suggest{
		{Text: "delete/v2", Description: "delete v2 function"},
		{Text: "delete/v1", Description: "delete v1 function"},
		{Text: "post/v1", Description: "post v1 function"},
		{Text: "get/v1", Description: "get"},
		{Text: "get/v2", Description: "get"},
	}
	assert.ElementsMatch(t, expected, result)

	// 单版本服务：以 operation 名为 key
	operationList = &model.OperationList{
		IsMultiple: false,
		ApiList: map[string]model.OperationDefinition{
			"get":    {Name: "get", Suggests: map[string]string{"": "get"}},
			"delete": {Name: "delete", Suggests: map[string]string{"": "delete v2 function"}},
			"post":   {Name: "post", Suggests: map[string]string{"": "post v1 function"}},
		},
	}
	result = getParamSuggests(operationList)
	expected = []prompt.Suggest{
		{Text: "get", Description: "get"},
		{Text: "delete", Description: "delete v2 function"},
		{Text: "post", Description: "post v1 function"},
	}
	assert.ElementsMatch(t, expected, result)
}

func TestGetParamDescription(t *testing.T) {
	operationList := model.OperationDefinition{Name: "delete"}
	result := getParamDescription(operationList, "delete")
	assert.Equal(t, "delete", result)
	operationList = model.OperationDefinition{Name: "delete", Suggests: map[string]string{"v1": "delete"}}
	result = getParamDescription(operationList, "delete/v2")
	assert.Equal(t, "delete", result)
	operationList = model.OperationDefinition{
		Name:     "delete",
		Suggests: map[string]string{"v2": "delete v2 function", "v1": "delete v1 function"},
	}
	result = getParamDescription(operationList, "delete/v2")
	assert.Equal(t, "delete v2 function", result)
}

func TestPrintOperationDescription(t *testing.T) {
	describe := "用户自定义键值对\n 格式为 --param1=value1 --param2=value2 ..."
	printOperationDescription(describe, write)
	assert.Equal(t, util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n  用户自定义键值对\n   格式为 --param1=value1 --param2=value2 ...\n", write.String())
	write.Reset()
}

func TestPrintOperationMethod(t *testing.T) {
	printOperationMethod("GET", write)
	assert.Equal(t, util.GetMessage(util.MSG_METHOD_TIPS)+"\n  GET\n\n", write.String())
	write.Reset()
}

func TestPrintOperationParams(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.ServiceCategory = "Test"
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"limit"}, Position: model.ParamPositionBody, ParamType: string(model.BooleanType), Usage: "这是limit参数",
			Minimum: math.MinInt64, Maximum: math.MaxInt64},
		{Name: []string{"availability_zone"}, Position: model.ParamPositionQuery, ParamType: string(model.StringType), Usage: "这是availability_zone参数",
			Minimum: math.MinInt64, Maximum: math.MaxInt64}}

	printOperationParams(ctx.Command, write)
	except := util.GetMessage(util.MSG_PARAMS_TIPS) + `
  --cli-region
    required	string	` + util.GetMessage(util.MSG_REGION_ID_TIPS) + `
  --availability_zone
    optional	string	query	这是availability_zone参数。
  --limit
    optional	boolean	body	这是limit参数。
`
	assert.Equal(t, except, write.String())
	write.Reset()
}

func TestAppendStrip(t *testing.T) {
	result := appendStrip("result", 3)
	assert.Equal(t, "  result ", result)
	result = appendStrip("result", 2)
	assert.Equal(t, "  result", result)
}

func TestGetSliceElemMaxLen(t *testing.T) {
	serviceCmd := []string{util.CliShortName, "HWCloudCliTest", "CreateDbUser", util.ParamPrefix + util.Help}
	result := getSliceElemMaxLen(serviceCmd)
	assert.Equal(t, 14, result)
}

func TestRemoveDuplicateParams(t *testing.T) {
	serviceCmd := []model.ServiceDefinition{
		{Service: prompt.Suggest{Text: "vpc", Description: "vpc v1"}},
		{Service: prompt.Suggest{Text: "vpc", Description: "vpc v2"}},
		{Service: prompt.Suggest{Text: "iam"}},
	}
	result := removeDupService(serviceCmd)
	expectedResult := []string{"vpc", "iam"}
	assert.Equal(t, expectedResult, result)
	serviceCmd = append(serviceCmd, model.ServiceDefinition{Service: prompt.Suggest{Text: "vpc"}})
	result = removeDupService(serviceCmd)
	assert.Equal(t, expectedResult, result)
}

func TestRemoveDupServiceSuggest(t *testing.T) {
	serviceCmd := []model.ServiceDefinition{
		{Service: prompt.Suggest{Text: "vpc", Description: "vpc v1"}},
		{Service: prompt.Suggest{Text: "vpc", Description: "vpc v2"}},
		{Service: prompt.Suggest{Text: "iam"}},
	}
	result := removeDupServiceSuggest(serviceCmd)
	expectedResult := []prompt.Suggest{
		{Text: "vpc", Description: "vpc v1"},
		{Text: "iam"},
	}
	assert.Equal(t, expectedResult, result)
	serviceCmd = append(serviceCmd, model.ServiceDefinition{Service: prompt.Suggest{Text: "vpc"}})
	result = removeDupServiceSuggest(serviceCmd)
	assert.Equal(t, expectedResult, result)
}

func TestPrintHelpTitleInChinese(t *testing.T) {
	oldLang := util.MsgLang
	util.MsgLang = util.LangCn
	defer func() { util.MsgLang = oldLang }()

	printServiceUsage("VPC", write)
	assert.Contains(t, write.String(), "用法:")
	write.Reset()

	printServiceInfo("VPC", write)
	assert.Contains(t, write.String(), "服务:")
	write.Reset()

	printOperationDescription("test description", write)
	assert.Contains(t, write.String(), "描述:")
	write.Reset()

	printOperationMethod("GET", write)
	assert.Contains(t, write.String(), "请求方式:")
	write.Reset()

	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.ServiceCategory = "Test"
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"limit"}, Position: model.ParamPositionBody, ParamType: string(model.BooleanType), Usage: "这是limit参数",
			Minimum: math.MinInt64, Maximum: math.MaxInt64}}
	printOperationParams(ctx.Command, write)
	assert.Contains(t, write.String(), "参数:")
	write.Reset()
}

func TestPrintHelpTitleInEnglish(t *testing.T) {
	oldLang := util.MsgLang
	util.MsgLang = util.LangEn
	defer func() { util.MsgLang = oldLang }()

	printServiceUsage("VPC", write)
	assert.Contains(t, write.String(), "Usage:")
	write.Reset()

	printServiceInfo("VPC", write)
	assert.Contains(t, write.String(), "Service:")
	write.Reset()

	printOperationDescription("test description", write)
	assert.Contains(t, write.String(), "Description:")
	write.Reset()

	printOperationMethod("GET", write)
	assert.Contains(t, write.String(), "Method:")
	write.Reset()

	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.ServiceCategory = "Test"
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"limit"}, Position: model.ParamPositionBody, ParamType: string(model.BooleanType), Usage: "limit usage",
			Minimum: math.MinInt64, Maximum: math.MaxInt64}}
	printOperationParams(ctx.Command, write)
	assert.Contains(t, write.String(), "Params:")
	write.Reset()
}
