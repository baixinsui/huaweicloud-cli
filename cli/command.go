// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"

	"github.com/c-bata/go-prompt"
	"golang.org/x/term"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
)

func printServiceUsage(service string, write io.Writer) {
	util.WritePrint(write, "%s\n  %s %s%s\n\n", util.GetMessage(util.MSG_USAGE_TIPS), util.CliShortName, service,
		" <operation> --param1=value1 --param2=value2 ...")
}

func printServiceInfo(service string, write io.Writer) {
	util.WritePrint(write, "%s\n  %s\n\n", util.GetMessage(util.MSG_SERVICE_TIPS), service)
}

func printServiceOperations(cmd *model.Command, write io.Writer) {
	operations, err := resource.GetMetaReader().GetServiceOperations(cmd)
	if err != nil {
		fmt.Println()
		util.Errorln(err)
		return
	}
	operationList := getParamMessage(operations)
	if strings.EqualFold(cmd.Service, model.CceOperate) {
		operationList = append(operationList, getCceOperate()...)
	}
	if strings.EqualFold(cmd.Service, model.HcopenOperate) {
		operationList = append(operationList, getHcopenOperate()...)
	}
	util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_AVAILABLE_OPERATIONS_TIPS))
	if err = sliceColumnPrint(write, operationList); err != nil {
		for _, operation := range operationList {
			util.NoteWrite(write, util.SpaceStr+operation)
		}
	}
	printServiceRegions(cmd, write)
	util.InfoWrite(write, util.NewlineSeparator+util.GetMessageWithTwoParam(util.MSG_OPERATION_HELP_TIPS,
		util.CliShortName, cmd.Service))
}

func printServiceRegions(cmd *model.Command, write io.Writer) {
	endpointList, err := resource.GetMetaReader().GetServiceEndpoints(cmd)
	if err != nil {
		util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_GET_SERVICE_ENDPOINTS_FAILED, err.Error()))
		return
	}
	if endpointList == nil || len(endpointList.GroupList) == 0 {
		return
	}
	regions := getRegionsFromEndpoints(endpointList)
	if len(regions) == 0 {
		return
	}
	sort.Strings(regions)
	util.WritePrint(write, "\n%s\n", util.GetMessage(util.MSG_AVAILABLE_REGIONS_TIPS))
	if err = sliceColumnPrint(write, regions); err != nil {
		for _, region := range regions {
			util.NoteWrite(write, util.SpaceStr+region)
		}
	}
}

func getParamMessage(operations *model.OperationList) []string {
	var operationList []string
	for key := range operations.ApiList {
		operationList = append(operationList, key)
	}
	sort.Strings(operationList)
	return operationList
}

func getParamSuggests(operations *model.OperationList) []prompt.Suggest {
	var operationList []prompt.Suggest
	for key, opeDef := range operations.ApiList {
		operationList = append(operationList, prompt.Suggest{Text: key, Description: getParamDescription(opeDef, key)})
	}
	sortPromptSuggest(operationList)
	return operationList
}

func getParamDescription(definition model.OperationDefinition, fallback string) string {
	var maxVersion, description string
	found := false
	for version, desc := range definition.Suggests {
		if !found || version > maxVersion {
			maxVersion = version
			description = desc
			found = true
		}
	}
	if found {
		return description
	}
	return fallback
}

func printOperationDescription(description string, write io.Writer) {
	util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_DESCRIPTION_TIPS))
	description = strings.Trim(description, util.OneSpaceStr)
	description = strings.Trim(description, util.NewlineSeparator)
	descriptionArr := strings.Split(description, util.NewlineSeparator)
	for _, description := range descriptionArr {
		util.WritePrint(write, "%s%s\n", util.SpaceStr, description)
	}
	fmt.Println()
}

func printOperationMethod(method string, write io.Writer) {
	util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_METHOD_TIPS))
	method = strings.Trim(method, util.OneSpaceStr)
	method = strings.Trim(method, util.NewlineSeparator)
	util.WritePrint(write, "%s%s\n\n", util.SpaceStr, method)
}

func printOperationParams(cmd *model.Command, write io.Writer) {
	var params []string
	paramInfo := "--cli-region\n    required\tstring\t" + getRegionOrProjectUsage(config.CliRegion)
	params = append(params, paramInfo)
	paramsLib := cmd.Params
	sort.Sort(model.ParamSlice(paramsLib))
	var paramType string
	symbol := "。"
	if cmd.Conf.Configuration.Language == util.LangEn {
		symbol = util.Separator
	}

	for _, param := range paramsLib {
		// 若为非必须用户输入的参数，则help命令不显示该参数
		if model.IsHiddenParams(param, cmd.Service) {
			continue
		}
		if strings.Contains(param.ParamType, util.ParamTypeNonFlag) {
			paramType = strings.ReplaceAll(param.ParamType, util.ParamTypeNonFlag, util.GetMessage(util.MSG_PARAM_TYPE_NOT_DECLARED_TIPS))
		} else {
			paramType = param.ParamType
		}
		paramInfo = fmt.Sprintf("--%s\n    %s\t%s\t%s\t%s%s", param.GetParamName(),
			getRequired(param), paramType, param.Position, getUsage(param, cmd.ServiceCategory, symbol), getConstraints(param))
		params = append(params, paramInfo)
	}

	if len(params) != 0 {
		util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_PARAMS_TIPS))
	}
	for _, param := range params {
		util.WritePrint(write, "%s%s\n", util.SpaceStr, param)
	}
}

func execute(ctx *model.Context, regionValue *common.InputParam) {
	var err error
	var cliRequest model.CLIRequest
	var response *http.Response
	cliRequest, err = constructCLIRequest(ctx, regionValue)
	if err != nil {
		util.Errorln(err)
		return
	}
	response, err = restInvoke(&cliRequest, &(ctx.DebugRequest), ctx.Command.Profile, ctx.Write)
	if err != nil {
		util.Errorln(err)
		return
	}
	if isDryRun() {
		return
	}
	if response == nil {
		util.Errorln(util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED,
			util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
		return
	}
	if ctx.Command.Wait != nil && util.IsSuccess(response.StatusCode) {
		waitExecute(ctx, response, cliRequest)
	}
	if err = processResponse(response, ctx); err != nil {
		util.Errorln(err)
	}
}

func sliceColumnPrint(w io.Writer, services []string) error {
	maxElemLen := getSliceElemMaxLen(services) + 2
	row, cols := getPrintRowAndCol(len(services), maxElemLen)
	if row == -1 && cols == -1 {
		return errors.New("failed to obtain terminal width, or the terminal width is too small")
	}

	result := make([][]string, row)
	for i := range result {
		result[i] = make([]string, cols)
	}
	k := 0
	for i := 0; i < cols; i++ {
		for j := 0; j < row; j++ {
			if k >= len(services) {
				break
			}
			result[j][i] = appendStrip(services[k], maxElemLen-len(services[k]))
			k++
		}
	}

	for i := 0; i < row; i++ {
		var rowString string
		for j := 0; j < cols; j++ {
			rowString += result[i][j]
		}
		util.NoteWrite(w, rowString)
	}
	return nil
}

func getPrintRowAndCol(paramLen, maxElemLen int) (int, int) {
	if maxElemLen == 0 {
		return -1, -1
	}
	wide, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return -1, -1
	}
	cols := wide / maxElemLen
	if cols == 0 {
		return -1, -1
	}
	row := paramLen / cols
	if paramLen%cols != 0 {
		row++
	}
	return row, cols
}

func appendStrip(v string, i int) string {
	v = util.SpaceStr + v
	for k := 0; k < i-2; k++ {
		v += util.OneSpaceStr
	}
	return v
}

func getSliceElemMaxLen(services []string) (maxLen int) {
	for _, service := range services {
		if len(service) > maxLen {
			maxLen = len(service)
		}
	}
	return
}

func removeDupService(params []model.ServiceDefinition) (result []string) {
	paramMap := map[string]struct{}{}
	for _, param := range params {
		if param.Service.Text == util.NullString {
			continue
		}
		if _, ok := paramMap[param.Service.Text]; !ok {
			paramMap[param.Service.Text] = struct{}{}
			result = append(result, param.Service.Text)
		}
	}
	return result
}

func removeDupServiceSuggest(params []model.ServiceDefinition) (result []prompt.Suggest) {
	paramMap := map[string]struct{}{}
	for _, param := range params {
		if param.Service.Text == util.NullString {
			continue
		}
		if _, ok := paramMap[param.Service.Text]; !ok {
			paramMap[param.Service.Text] = struct{}{}
			result = append(result, param.Service)
		}
	}
	return result
}
