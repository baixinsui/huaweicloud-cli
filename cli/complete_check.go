// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"strconv"
	"strings"

	"github.com/chnsz/go-prompt"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func dontContainsRegion(options common.InputParams) bool {
	_, containsRegion := options[config.RegionOldParam]
	_, containsRegionWithCli := options[config.CliRegion]
	return containsRegion || containsRegionWithCli
}

// 获取当前接口待补全的参数：同时完成：1.校验参数合法性；2.非必要参数不展示；3.纯数组类型参数直接提示数字
func getApiParamPrompts(compCtx *model.Context, paramSlice []prompt.Suggest) []prompt.Suggest {
	if err := compCtx.TransformInputParams(); err != nil {
		return paramSlice
	}
	if !dontContainsRegion(compCtx.Options) {
		// 添加默认参数cli-region
		paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + config.CliRegion,
			Description: "(required) [string] " + getRegionOrProjectUsage(config.CliRegion)})
	}
	var description string
	for _, apiParam := range compCtx.Command.Params {
		if len(apiParam.Name) == 0 || model.IsHiddenParams(apiParam, compCtx.Command.Service) {
			continue
		}
		promptParamName := buildPromptParamName(apiParam)
		if len(promptParamName) == 0 {
			continue
		}
		description = buildPromptParamDesc(apiParam, compCtx.Command.ServiceCategory)
		for _, name := range promptParamName {
			paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + name, Description: description})
		}
	}
	sortPromptSuggest(paramSlice)
	return paramSlice
}

func isNotInputted(matched common.LastMatched) bool {
	return len(matched.Partial) == 0 && len(matched.Total) == 0
}

func buildPromptParamName(apiParam common.InnerParam) []string {
	if isNotInputted(apiParam.LastMatched) {
		return buildNotInputtedParamName(apiParam)
	}
	if len(apiParam.LastMatched.Partial) != 0 {
		// 部分匹配的部分,若与参数名前半部分(不含[N]或{*})完全匹配,则此参数不再提示
		matchedPart := apiParam.Name[:len(apiParam.LastMatched.Partial)]
		if !util.IsElemInSlice(util.ParamObject, matchedPart) && !util.IsElemInSlice(util.ParamArray, matchedPart) {
			return []string{}
		}
	}
	if util.IsElemInSlice(util.ParamObject, apiParam.Name) {
		return []string{apiParam.GetParamName()}
	}
	if util.IsElemInSlice(util.ParamArray, apiParam.Name) {
		return buildArrayPrompt(apiParam)
	}
	return []string{}
}

// 构造待提示参数的描述信息
func buildPromptParamDesc(apiParam common.InnerParam, category string) string {
	description := replaceSpecialCharacters(apiParam.Usage)
	if isNeedChangeDescription(apiParam, category) {
		description = getRegionOrProjectUsage(config.CliProjectId)
	}
	if apiParam.ParamType != util.NullString {
		if strings.Contains(apiParam.ParamType, util.ParamTypeNonFlag) {
			apiParam.ParamType = strings.ReplaceAll(apiParam.ParamType, util.ParamTypeNonFlag, util.GetMessage(util.MSG_PARAM_TYPE_NOT_DECLARED_TIPS))
		}
		description = util.LeftBracket + apiParam.ParamType + util.RightBracket + util.OneSpaceStr + description
	}
	if apiParam.Required && isNotInputted(apiParam.LastMatched) {
		description = "(required) " + description
	}
	return description
}

// 替换描述信息中的特殊字符
func replaceSpecialCharacters(desc string) string {
	for _, v := range []string{util.Tabs, "•"} {
		desc = strings.ReplaceAll(desc, v, util.NullString)
	}
	return desc
}

// 根据数组类型参数的名称构建提示时的参数名
func buildNotInputtedParamName(apiParam common.InnerParam) []string {
	if util.IsElemInSlice(util.ParamArray, apiParam.Name) && !util.IsElemInSlice(util.ParamObject, apiParam.Name) {
		return []string{strings.ReplaceAll(apiParam.GetParamName(), util.ParamArray, itemInitIndex)}
	}
	return []string{apiParam.GetParamName()}
}

// 根据数组类型参数的名称构建提示时的参数名
func buildArrayPrompt(apiParam common.InnerParam) []string {
	lastMatched := model.GetLastParam(apiParam.LastMatched.Total, apiParam.LastMatched.Partial)
	if len(lastMatched) == 0 {
		return []string{strings.ReplaceAll(apiParam.GetParamName(), util.ParamArray, itemInitIndex)}
	}
	match := make([]string, len(lastMatched))
	copy(match, lastMatched)
	// 匹配过程中会修改切片的索引位的值,导致apiParam.LastMatched的修改,使下次补全的参数有误,故此处使用其复制对象作为入参
	if len(apiParam.Name) == len(lastMatched) {
		return buildTotalMatchArrayPrompt(apiParam, match)
	}
	return buildPartialMatchArrayPrompt(apiParam, match)
}

// 对于纯数组类型的参数，根据已输入的排序后最后一个‘部分匹配’参数，构造该参数的下一个提示名称
func buildPartialMatchArrayPrompt(apiParam common.InnerParam, inputParamKeys []string) []string {
	var prompts []string
	suffix := util.Separator + strings.ReplaceAll(strings.Join(apiParam.Name[len(inputParamKeys):], util.Separator), util.ParamArray, itemInitIndex)
	for i := len(inputParamKeys) - 1; i >= 0; i-- {
		if apiParam.Name[i] == util.ParamArray && util.IsDigits(inputParamKeys[i]) {
			value, err := strconv.Atoi(inputParamKeys[i])
			if err != nil {
				return []string{apiParam.GetParamName()}
			}
			inputParamKeys[i] = strconv.Itoa(value + 1)
			prompts = append(prompts, strings.Join(inputParamKeys, util.Separator)+suffix)
			inputParamKeys[i] = itemInitIndex
		}
	}
	return prompts
}

// 对于纯数组类型的参数，根据已输入的排序后最后一个‘完全匹配’参数，构造该参数的下一个提示名称
func buildTotalMatchArrayPrompt(apiParam common.InnerParam, inputParamKeys []string) []string {
	var prompts []string
	acrossNTime := 0
	for i := len(apiParam.Name) - 1; i >= 0; i-- {
		if apiParam.Name[i] == util.ParamArray && util.IsDigits(inputParamKeys[i]) {
			acrossNTime++
			value, err := strconv.Atoi(inputParamKeys[i])
			if err != nil {
				return []string{apiParam.GetParamName()}
			}
			// 预防超出数组个数最大限制
			if acrossNTime == 1 && apiParam.MaxItems > 0 && float64(value+1) > apiParam.MaxItems {
				inputParamKeys[i] = itemInitIndex
				continue
			}
			inputParamKeys[i] = strconv.Itoa(value + 1)
			prompts = append(prompts, strings.Join(inputParamKeys, util.Separator))
			inputParamKeys[i] = itemInitIndex
		}
	}
	return prompts
}

// 补全系统命令参数，对已输入paramKey校验（即当前命令是否允许输入该参数）
func (c *Complete) checkSysParamLegal(ctx *model.Context, paramCommand []string) bool {
	if model.IsParam(c.CurrentArgs) && strings.Contains(c.CurrentArgs, util.EqualSign) {
		paramKey, paramValue := model.GetParamDetail(c.CurrentArgs)
		ctx.InputParams[paramKey] = &common.InputParam{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
	}
	var isAllowed bool
	for inputParamKey := range ctx.InputParams {
		isAllowed = false
		for _, param := range paramCommand {
			// 自动补全时,输入已过期参数后,不继续补全
			if util.IsElemInSlice(param, config.GetExpiredParams()) {
				continue
			}
			param = withCliFirst(param)
			if util.IsElemInSliceIgnoreCase(inputParamKey, model.SysParamWhiteList) || isTheSameParam(inputParamKey, param) {
				isAllowed = true
				break
			}
		}
		if !isAllowed {
			return false
		}
	}
	return true
}

// 避免提示互相冲突的参数,如:table输出与json输出; account与AK/SK,Token; cli-custom值为true时,与除cli-profile外的参数冲突
func isConflictParam(currentParamKey, currentParamValue string, suggestParam string) bool {
	// 避免提示不建议用户使用的参数
	if isTheSameParam(currentParamKey, suggestParam) {
		return true
	}
	outputConflict := [][]string{{config.OutputRowsParam, config.OutputColsParam, util.CliOutputNum}, {config.JsonFilterParam}}
	certConflict := [][]string{config.AkSkAuthentication, config.AccountAuthentication, config.TokenAuthentication, {config.CliSourceProfile}}
	currentParamGroup := config.IndexInitValue
	suggestParamGroup := config.IndexInitValue
	for _, conflictParams := range [][][]string{outputConflict, certConflict} {
		for index, group := range conflictParams {
			if model.IsContainReservedParam(currentParamKey, group) != util.NullString {
				currentParamGroup = index
			}
			if model.IsContainReservedParam(suggestParam, group) != util.NullString {
				suggestParamGroup = index
			}
			if currentParamGroup != config.IndexInitValue && suggestParamGroup != config.IndexInitValue {
				return currentParamGroup != suggestParamGroup
			}
		}
		currentParamGroup = config.IndexInitValue
		suggestParamGroup = config.IndexInitValue
	}
	if currentParamKey == config.CliCustom && util.UnquoteValue(currentParamValue) == util.TrueStr {
		if suggestParam == config.CliProfile {
			return false
		}
		return model.IsContainReservedParam(suggestParam, config.GetConfigureSetParams()) != util.NullString
	}
	if currentParamKey != config.CliProfile &&
		model.IsContainReservedParam(suggestParam, config.GetConfigureSetParams()) != util.NullString {
		return currentParamKey == config.CliCustom
	}
	return false
}

// 仅输入系统命令service的情况下，判断已输入的参数是否合法
func (c *Complete) checkSysParamLegalWhenOnlyService(ctx *model.Context) bool {
	paramList, ok := model.GetSystemParamMap()[ctx.Command.Service]
	if !ok {
		return c.checkSysParamLegal(ctx, model.SysParamWhiteList)
	}
	var allowParams []string
	allParams := map[string]bool{}
	for _, paramsFunc := range paramList {
		for _, param := range paramsFunc() {
			exist, ok := allParams[param]
			if ok && exist {
				continue
			}
			allParams[param] = true
			allowParams = append(allowParams, param)
		}
	}
	return c.checkSysParamLegal(ctx, allowParams)
}
