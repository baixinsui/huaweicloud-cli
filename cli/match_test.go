// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/chnsz/go-prompt"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
)

func TestIsServiceValid(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "ecs"
	err = isServiceValid(ctx.Command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "ECS", ctx.Command.Service)
	assert.Contains(t, ctx.Command.ServiceCategory, "products")
}

func TestMatchService(t *testing.T) {
	serviceDefinition := []model.ServiceDefinition{
		{Service: prompt.Suggest{Text: "HWCloudCliTest"}, Category: "Test", IsGlobal: false},
		{Service: prompt.Suggest{Text: "VPC"}, Category: "网络", IsGlobal: false},
		{Service: prompt.Suggest{Text: "IAM"}, Category: "管理与部署", IsGlobal: true}}
	cmd := model.NewCommand()
	cmd.Service = "hwcloudclitest"
	err := matchService(cmd, serviceDefinition)
	assert.Equal(t, "HWCloudCliTest", cmd.Service)
	assert.Equal(t, "Test", cmd.ServiceCategory)
	assert.Nil(t, err)
	assert.False(t, config.IsGlobalService)
	cmd = model.NewCommand()
	cmd.Service = "hwcloud"
	err = matchService(cmd, serviceDefinition)
	assert.Equal(t, "hwcloud", cmd.Service)
	assert.Equal(t, util.NullString, cmd.ServiceCategory)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, cmd.Service)))
	assert.False(t, config.IsGlobalService)
	cmd = model.NewCommand()
	cmd.Service = "IAM"
	err = matchService(cmd, serviceDefinition)
	assert.Equal(t, "IAM", cmd.Service)
	assert.Equal(t, "管理与部署", cmd.ServiceCategory)
	assert.Nil(t, err)
	assert.True(t, config.IsGlobalService)
	config.IsGlobalService = false
}

func TestIsOperationValid(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "VPC"
	ctx.Command.Operation = "ListVpcs"
	_, err = isOperationValid(ctx.Command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "ListVpcs", strings.Split(ctx.Command.Operation, util.RefSeparator)[0])
	assert.True(t, ctx.Command.IsMultipleVersion)
}

func TestMatchOperation(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{AccessKeyId: "testak", SecretAccessKey: "testsk", Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	for _, service := range []string{"VPC", "ECS"} {
		ctx.Command.Service = service
		operations, err := resource.GetMetaReader().GetServiceOperations(ctx.Command)
		assert.Nil(t, err)
		assert.NotNil(t, operations)
		if err != nil || len(operations.ApiList) == 0 {
			return
		}
		var api string
		var version string
		for operation := range operations.ApiList {
			api, version = splitOpKeyForTest(operation)
			break
		}
		// 输入 name（无版本）：校验成功并规范为展示 key
		ctx.Command.Operation = api
		assert.Nil(t, matchOperation(ctx.Command, operations))
		// 输入展示 key（name/version）：精确/兜底匹配成功并规范为标准 key
		if version != "" {
			ctx.Command.Operation = api + util.RefSeparator + version
			err = matchOperation(ctx.Command, operations)
			assert.Nil(t, err)
			if err != nil {
				return
			}
			assert.Equal(t, strings.ToLower(api+util.RefSeparator+version), strings.ToLower(ctx.Command.Operation))
		}
	}
}

// splitOpKeyForTest 拆分展示 key 为 name 与 version
func splitOpKeyForTest(key string) (name, version string) {
	if i := strings.Index(key, util.RefSeparator); i >= 0 {
		return key[:i], key[i+len(util.RefSeparator):]
	}
	return key, ""
}

func TestCheckServiceAndOperation(t *testing.T) {
	ctx := model.NewContext()
	ctx.Write = write
	flag := checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.False(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Service = "testNotExistService"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.False(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Service = "VPC"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)

	ctx.InputParams = common.InputParams{"limit": &common.InputParam{Value: "10"}}
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)

	ctx.Command.SetHelp(true)
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Operation = "NotExistOperation"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Operation = "ListVpcs/v2"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.True(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Operation = util.NullString
	ctx.InputParams = common.InputParams{"output": &common.InputParam{Value: "json", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestIsRegionValid(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "VPC"
	ctx.Command.Operation = "ListVpcs"
	err = isRegionValid(ctx.Command, "cn-north-4", util.NullString)
	assert.Nil(t, err)
	err = isRegionValid(ctx.Command, "test", util.NullString)
	assert.ErrorContains(t, err, "cn-north-4")
	assert.ErrorContains(t, err, "cn-north-1")
	ctx.Command.SetHelp(true)
	err = isRegionValid(ctx.Command, util.NullString, util.NullString)
	assert.Nil(t, err)
	ctx.Command.SetHelp(false)
	err = isRegionValid(ctx.Command, util.NullString, util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INPUT_VALID_REGION_TIPS)))
	ctx.Command.Service = "testNotExistService"
	err = isRegionValid(ctx.Command, "cn-north-4", config.CliRegion)
	assert.ErrorContains(t, err, "testNotExistService")
}

func TestCheckRegionAndAssignHost(t *testing.T) {
	command := model.NewCommand()
	endpoints := &model.EndpointList{GroupList: []model.EndpointDefinition{
		{Region: "test1", Endpoints: []string{"test1.endpoint.xx"}, GroupId: "testGroupId1"},
		{Region: "test2", Endpoints: []string{"test2.endpoint.xx"}, GroupId: "testGroupId2"}}}
	err := checkRegionAndAssignHost(command, endpoints, "test1", config.CliRegion)
	assert.Nil(t, err)
	err = checkRegionAndAssignHost(command, endpoints, "test", config.CliRegion)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.CliRegion, "\ntest1\ntest2")))
	command.Service = model.IamServer
	err = checkRegionAndAssignHost(command, endpoints, "test2", config.CliRegion)
	assert.Nil(t, err)
	assert.Equal(t, []string{"test2.endpoint.xx"}, command.HostList)
}

func TestRegionErrorMessage(t *testing.T) {
	endpoints := &model.EndpointList{GroupList: []model.EndpointDefinition{
		{Region: "test1", GroupId: "testGroupId1", Endpoints: []string{"test1.endpoint.xx"}},
		{Region: "test2", GroupId: "testGroupId1", Endpoints: []string{"test2.endpoint.xx"}}}}
	err := regionErrorMessage(endpoints, config.RegionOldParam)
	regionStr := "\ntest1\ntest2"
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionOldParam, regionStr)))

	err = regionErrorMessage(endpoints, config.CliRegion)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.CliRegion, regionStr)))

	err = regionErrorMessage(endpoints, util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED, regionStr)))
}

func TestGetRegionsFromEndpoints(t *testing.T) {
	endpoints := &model.EndpointList{}
	regions := getRegionsFromEndpoints(endpoints)
	assert.True(t, len(regions) == 0)
	endpoints.GroupList = []model.EndpointDefinition{
		{Region: "test1", GroupId: "testGroupId1", Endpoints: []string{"test1.endpoint.xx"}},
		{Region: "test1", GroupId: "testGroupId2", Endpoints: []string{"test2.endpoint.xx"}},
		{Region: "test2", GroupId: "testGroupId2", Endpoints: []string{"test3.endpoint.xx"}},
	}
	regions = getRegionsFromEndpoints(endpoints)
	assert.Len(t, regions, 2)
}
