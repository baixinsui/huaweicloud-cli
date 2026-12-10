// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/chnsz/go-prompt"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
)

type Complete struct {
	CurrentArgs string
	Args        []string
	Parameter   []string
}

// AutoCompletion 进行命令自动补全
func (c *Complete) AutoCompletion(ctx *model.Context) []prompt.Suggest {
	util.DebugMode = false
	util.WarnMode = false
	args := c.Args
	currentArgs := c.CurrentArgs
	resultList := make([]prompt.Suggest, 0)

	// 校验参数是否重复及各参数的格式是否合法
	if !checkCompParamFormatAndDup(c) {
		return resultList
	}
	ctx.Command.SetAutoComplete(true)
	ctx.Write = os.Stdout
	if len(args) == 2 {
		ctx.Command.Service = args[0]
		ctx.Command.Operation = args[1]
	} else if len(args) == 1 {
		ctx.Command.Service = args[0]
	}
	inputParams, err := buildInputParams(ctx.Command, c.Parameter)
	if err != nil {
		return resultList
	}
	ctx.InputParams = inputParams
	if cmdNeedSendReq(ctx.Command) {
		// 构建ClientSkpSecureVerify便于后续处理
		if err = model.BuildSkpSecureVerify(ctx.Command, ctx.InputParams); err != nil {
			return resultList
		}
	}
	// 设置自动补全过程中发送请求的默认超时时间ReadTimeout1秒,ConnectTimeout500毫秒
	config.TimeoutMap[config.ReadTimeoutOldParam] = time.Second
	config.TimeoutMap[config.ConnectTimeoutOldParam] = 500 * time.Millisecond

	if len(args) >= 1 {
		return c.serviceAutoComplete(ctx)
	}

	// 校验当前已输入系统参数的合法性
	if !c.checkSysParamLegal(ctx, rootLevelParams) {
		return resultList
	}
	if strings.Contains(currentArgs, util.EqualSign) {
		// 有等号时补全参数的value
		return c.completeSysParamValues(ctx.Command)
	}
	if strings.HasPrefix(currentArgs, util.ParamOnePrefix) {
		// 补全系统参数
		return getSysCommandPromptSuggest(ctx, rootLevelParams)
	}
	// 获取所有服务
	if serviceDefinitionList, err := resource.GetMetaReader().GetAllServices(); err == nil {
		resultList = removeDupServiceSuggest(serviceDefinitionList)
	}
	resultList = append(resultList, buildSystemCommandSuggest()...)
	sortPromptSuggest(resultList)
	return resultList
}

// 待补全的参数，优先取其带cli-前缀的格式
func withCliFirst(param string) string {
	if paramWithCli, ok := config.ReservedParamLib[param]; ok {
		return paramWithCli
	}
	return param
}

// 补全系统命令参数时不重复提示已输入参数
func getSysCommandPromptSuggest(ctx *model.Context, paramCommand []string) []prompt.Suggest {
	suggestList := make([]prompt.Suggest, 0)
	var flag bool
	if ctx.Command.GetHelp() {
		return suggestList
	}
	needSkpCustomFlag := needSkpCustomFlagParam(ctx.Command)
	reservedParamOptions := config.GetSysParamDescTip()
	expiredParams := config.GetExpiredParams()
	for _, suggestParam := range paramCommand {
		if util.IsElemInSlice(suggestParam, expiredParams) || suggestParam == config.Interactive {
			continue
		}
		suggestParam = withCliFirst(suggestParam)
		if needSkpCustomFlag && suggestParam == config.CliCustom {
			continue
		}
		for inputParamKey, inputParamValue := range ctx.InputParams {
			if isConflictParam(inputParamKey, inputParamValue.Value, suggestParam) {
				flag = true
				break
			}
		}
		if flag {
			flag = false
			continue
		}
		// 如果是configure delete命令,cli-profile为必填参数,此时参数的Description要与其他命令区分
		if suggestParam == config.CliProfile && isProfileFieldRequired(ctx.Command) {
			suggestList = append(suggestList, prompt.Suggest{Text: util.ParamPrefix + suggestParam, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIPS)})
			continue
		}
		if paramDescription, ok := reservedParamOptions[suggestParam]; ok {
			// 截取首行作为补全摘要，避免多行描述破坏 go-prompt 排版
			if idx := strings.IndexAny(paramDescription, "\n"); idx >= 0 {
				paramDescription = paramDescription[:idx]
			}
			suggestList = append(suggestList, prompt.Suggest{Text: util.ParamPrefix + suggestParam, Description: paramDescription})
		}
	}
	return suggestList
}

// 若当前待提示的参数是cli-profile,且当前命令是configure delete,则cli-profile提示信息特殊处理
func isProfileFieldRequired(autoCompleteCommand *model.Command) bool {
	return autoCompleteCommand.Service == model.ConfigureOperate && autoCompleteCommand.Operation == config.DeleteOperation
}

// 若当前是交互模式,且命令是configure set,则不提示cli-custom参数.因为该参数缺省为“--cli-custom=false”,若提示用户可能赋值为true,可能会出现交互式中无法退出的问题
func needSkpCustomFlagParam(autoCompleteCommand *model.Command) bool {
	return util.InteractiveMode && autoCompleteCommand.Service == model.ConfigureOperate && autoCompleteCommand.Operation == config.SetOperation
}

// 判断当前参数与待补全的参数是否相等
func isTheSameParam(inputParam, param string) bool {
	if strings.EqualFold(param, util.ParamYes) {
		return strings.EqualFold(inputParam, param)
	}
	if model.IsNoValueParam(util.ParamPrefix + param) {
		return strings.EqualFold(inputParam, util.ParamPrefix+param)
	}
	return inputParam == param
}

func PrintAutoComplete(w io.Writer, services []prompt.Suggest, currentArgs string) {
	if len(services) == 0 {
		return
	}
	for _, service := range services {
		if !strings.HasPrefix(strings.ToLower(service.Text), strings.ToLower(currentArgs)) {
			continue
		}
		if strings.Contains(currentArgs, util.EqualSign) {
			if split := strings.Split(service.Text, util.EqualSign); len(split) > 1 {
				util.WritePrint(w, "%s\n", split[1])
			}
		} else {
			util.WritePrint(w, "%s\n", service.Text)
		}
	}
}

func PrintAutoCompleteForToolKit(w io.Writer, services []prompt.Suggest, currentArgs string) {
	if len(services) == 0 {
		return
	}
	var newServices []prompt.Suggest
	for _, service := range services {
		if !strings.HasPrefix(strings.ToLower(service.Text), strings.ToLower(currentArgs)) {
			continue
		}
		if strings.Contains(currentArgs, util.EqualSign) {
			if split := strings.Split(service.Text, util.EqualSign); len(split) > 1 {
				newServices = append(newServices, prompt.Suggest{Text: split[1], Description: service.Description})
			}
		} else {
			newServices = append(newServices, service)
		}
	}
	jsonStr, err := util.ToEscapeByte(newServices)
	if err == nil {
		util.WritePrint(w, "%s\n", string(jsonStr))
	}
}

// 自动补全系统命令或服务接口参数
func (c *Complete) serviceAutoComplete(ctx *model.Context) []prompt.Suggest {
	if ctx.Command.Service == util.NullString {
		return nil
	}
	// 获取系统命令及参数
	sysCommands := model.GetSysCommand()
	if util.IsElemInSlice(strings.ToLower(ctx.Command.Service), sysCommands) {
		return c.getSystemParam(ctx)
	}
	// 获取服务及接口参数
	return c.getServiceParameter(ctx)
}

// 获取系统命令或参数
func (c *Complete) getSystemParam(ctx *model.Context) []prompt.Suggest {
	ctx.Command.Service = strings.ToLower(ctx.Command.Service)
	if ctx.Command.Operation == util.NullString {
		if ctx.Command.Service == model.UpdateOperate {
			return c.completeUpdateParam(ctx)
		} else if systemOperationSuggest, ok := systemOperationSuggests[ctx.Command.Service]; ok {
			if c.checkSysParamLegalWhenOnlyService(ctx) {
				return systemOperationSuggest()
			}
		}
	} else {
		return c.getSystemCommandParam(ctx)
	}
	return []prompt.Suggest{}
}

// 校验和补全update命令的参数
func (c *Complete) completeUpdateParam(ctx *model.Context) []prompt.Suggest {
	// 校验当前已输入的update命令参数的合法性
	if !c.checkSysParamLegal(ctx, config.GetUpdateParams()) {
		return nil
	}
	if strings.Contains(c.CurrentArgs, util.EqualSign) {
		return c.completeSysParamValues(ctx.Command)
	}
	return getSysCommandPromptSuggest(ctx, config.GetUpdateParams())
}

// 获取configure/log/template/meta的相关参数
func (c *Complete) getSystemCommandParam(ctx *model.Context) []prompt.Suggest {
	ctx.Command.Operation = strings.ToLower(ctx.Command.Operation)
	if paramList, ok := model.GetSystemParamMap()[ctx.Command.Service]; ok {
		sysParameterFunc, ok := paramList[ctx.Command.Operation]
		if !ok {
			return []prompt.Suggest{}
		}
		sysParameter := sysParameterFunc()
		if len(sysParameter) == 0 {
			return []prompt.Suggest{}
		}
		// 校验当前已输入的configure/log/template/meta命令参数的合法性
		if !c.checkSysParamLegal(ctx, sysParameter) {
			return []prompt.Suggest{}
		}
		if strings.Contains(c.CurrentArgs, util.EqualSign) {
			return c.completeSysParamValues(ctx.Command)
		}
		return getSysCommandPromptSuggest(ctx, sysParameter)
	}
	return []prompt.Suggest{}
}

// 根据当前系统参数判断是否要补全参数的value值
func (c *Complete) completeSysParamValues(autoCompleteCommand *model.Command) []prompt.Suggest {
	paramSlice := make([]prompt.Suggest, 0)
	if !model.IsParam(c.CurrentArgs) {
		return paramSlice
	}
	idx := strings.Index(c.CurrentArgs, util.EqualSign)
	// CLI参数类型为"--key=value",idx<=2时代表用户输入参数错误
	if idx <= 2 {
		return paramSlice
	}
	// configure set 命令在交互模式下不提示custom参数
	paramSlice, _ = buildSysParamValueSuggest(autoCompleteCommand.Conf, c.CurrentArgs[2:idx], needSkpCustomFlagParam(autoCompleteCommand))
	return paramSlice
}

// 补全系统参数的value值，例如：--level，--cli-lang，--cli-mode，--cli-custom，--cli-profile, cli-output-num
func buildSysParamValueSuggest(conf *config.Conf, currentParamKey string, isSkpCustomFlag bool) ([]prompt.Suggest, bool) {
	paramSlice := make([]prompt.Suggest, 0)
	if sysParamFunc, ok := config.SystemParamValue[currentParamKey]; ok {
		if isSkpCustomFlag && currentParamKey == config.CliCustom {
			paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(util.FalseStr)})
			return paramSlice, true
		}
		sysParamValue := sysParamFunc()
		if currentParamKey == config.CliMode {
			sysParamValue = config.GetShowModeList()
		}
		for _, value := range sysParamValue {
			paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(value)})
		}
		sortPromptSuggest(paramSlice)
		return paramSlice, true
	}
	if currentParamKey != config.CliProfile {
		return paramSlice, false
	}
	if conf.GetErr != nil {
		return paramSlice, true
	}
	for _, pf := range conf.Configuration.Profiles {
		paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(pf.ProfileName)})
	}
	sortPromptSuggest(paramSlice)
	return paramSlice, true
}

// 获取服务接口或参数
func (c *Complete) getServiceParameter(ctx *model.Context) []prompt.Suggest {
	argsLen := len(c.Args)
	ctx.Command.Service = strings.ToLower(c.Args[0])
	serviceParamSlice := make([]prompt.Suggest, 0)
	if argsLen == 1 {
		if isServiceValid(ctx.Command) != nil {
			return serviceParamSlice
		}
		if operations, err := resource.GetMetaReader().GetServiceOperations(ctx.Command); err == nil {
			serviceParamSlice = getParamSuggests(operations)
		}
	} else if argsLen == 2 {
		serviceParamSlice = c.getServiceParam(ctx)
	}
	return serviceParamSlice
}

// 拼接api接口名和版本号
func combApiAndVersion(apiName string, version string) string {
	return apiName + util.RefSeparator + version
}

// 获取服务参数列表
func (c *Complete) getServiceParam(ctx *model.Context) []prompt.Suggest {
	paramSlice := make([]prompt.Suggest, 0)
	if err := isServiceValid(ctx.Command); err != nil {
		return paramSlice
	}
	if _, err := isOperationValid(ctx.Command); err != nil {
		return paramSlice
	}
	endpointList, err := resource.GetMetaReader().GetServiceEndpoints(ctx.Command)
	if err != nil {
		return paramSlice
	}
	if model.IsParam(c.CurrentArgs) {
		paramKey, paramValue := model.GetParamDetail(c.CurrentArgs)
		if len(paramValue) > 0 {
			ctx.InputParams[paramKey] = &common.InputParam{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
		}
	}
	currentRegionValue, currentRegionKey, _ := getRegionForYaml(ctx)
	if checkRegionAndAssignHost(ctx.Command, endpointList, currentRegionValue.Value, currentRegionKey) != nil {
		return c.completeRegionValue(currentRegionKey, currentRegionValue.Value, getRegionsFromEndpoints(endpointList))
	}
	if err = resource.GetMetaReader().GetApiDetails(ctx.Command); err != nil {
		return paramSlice
	}
	// yaml不以region区分,则无法从中获取Host,需要手动赋值来自于endpoints的autoCompleteCommand.HostList
	ctx.Command.Request.HostList = ctx.Command.HostList
	// 输入等号时提示参数值
	if strings.Contains(c.CurrentArgs, util.EqualSign) {
		return c.completeParamValues(ctx, currentRegionValue)
	}
	if ctx.Command.GetHelp() || ctx.Command.GetSkeleton() {
		return paramSlice
	}
	// 校验参数合法性；非必要参数不展示；纯数组类型参数直接提示数字
	return getApiParamPrompts(ctx, paramSlice)
}

// 当前region不正确时，提示正确的region值
func (c *Complete) completeRegionValue(regionKey, regionValue string, allowRegions []string) []prompt.Suggest {
	paramSlice := make([]prompt.Suggest, 0)
	// 当错误的region值来自于cli-region时,且complete.CurrentArgs不是“--cli-region=”,说明region存在于complete.Parameter中，无法挽回，故不再提示任何内容；
	// 若complete.CurrentArgs为“--cli-region=”,会因为参数重复而终止提示；
	if regionKey == config.CliRegion && util.ParamPrefix+config.CliRegion+util.EqualSign+regionValue != c.CurrentArgs {
		return paramSlice
	}
	promptRegionKey := util.ParamPrefix + config.RegionOldParam + util.EqualSign
	/* 以下情况,提示region的正确取值时,参数名为“--cli-region”:
	   1. 命令行中已输入“--cli-region=正确的region值的一部分”
	   2. 已存在“--region=错误的region值” (此处用于保证:命令中已输入“--region=错误的region值”的情况下,继续输入“--r”的时候,不会再次提示“--region”参数)
	   3. 命令中未输入region参数且配置项的region值不正确时
	*/
	if regionKey == config.CliRegion || (regionKey == config.RegionOldParam && len(c.Parameter) >= 1) ||
		strings.HasPrefix(util.ParamPrefix+config.CliRegion+util.EqualSign, c.CurrentArgs) {
		promptRegionKey = util.ParamPrefix + config.CliRegion + util.EqualSign
	}
	for _, value := range allowRegions {
		paramSlice = append(paramSlice, prompt.Suggest{Text: promptRegionKey + strconv.Quote(value)})
	}
	sortPromptSuggest(paramSlice)
	return paramSlice
}

// 自动补全当前参数的value值
func (c *Complete) completeParamValues(compCtx *model.Context, regionValue *common.InputParam) []prompt.Suggest {
	paramSlice := make([]prompt.Suggest, 0)
	if compCtx.Command == nil || !model.IsParam(c.CurrentArgs) {
		return paramSlice
	}
	idx := strings.Index(c.CurrentArgs, util.EqualSign)
	// CLI参数类型为"--key=value",idx<=2时代表用户输入参数错误
	if idx <= 2 {
		return paramSlice
	}
	currentParamKey := c.CurrentArgs[2:idx]
	if currentParamKey == config.CliRegion {
		if regionId := projectIdIsPrompted(compCtx.InputParams); regionId != util.NullString {
			return []prompt.Suggest{{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(regionId)}}
		}
		regionList, err := getServiceRegions(compCtx.Command)
		if err == nil {
			for _, value := range regionList {
				paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(value)})
			}
			sortPromptSuggest(paramSlice)
		}
		return paramSlice
	}
	if compCtx.Command.GetHelp() || compCtx.Command.GetSkeleton() {
		return paramSlice
	}

	if paramSlice, matched := buildSysParamValueSuggest(compCtx.Command.Conf, currentParamKey, false); matched {
		return paramSlice
	}
	if compCtx.Command == nil || len(compCtx.Command.Params) == 0 {
		return paramSlice
	}
	for _, param := range compCtx.Command.Params {
		if model.IsTotalMatch(model.GetMatchType(param, &common.InputParam{}, currentParamKey)) {
			if completeProjectID(compCtx.Command.ServiceCategory, param) {
				return completeProjectIDValue(compCtx, regionValue)
			}
			return getParamValueFromYaml(param, c.CurrentArgs[:idx+1])
		}
	}
	return paramSlice
}

// 从endpoints中收集服务支持的region列表
func getServiceRegions(command *model.Command) ([]string, error) {
	endpointList, err := resource.GetMetaReader().GetServiceEndpoints(command)
	if err != nil {
		return nil, err
	}
	return getRegionsFromEndpoints(endpointList), nil
}

// 根据当前命令中的内容判断project_id的值是否来自于交互式提示
func projectIdIsPrompted(params common.InputParams) string {
	if len(promptProjectIDs) == 0 {
		return util.NullString
	}
	projectValue, ok := params[model.ApiParamProjectId]
	if !ok {
		// 若当前命令行中无project_id参数，清空已获取的project列表
		promptProjectIDs = map[string]string{}
		return util.NullString
	}
	regionId, ok := promptProjectIDs[util.UnquoteValue(projectValue.Value)]
	if ok {
		return regionId
	}
	return util.NullString
}

// 仅交互式模式下支持补全projectID值
func completeProjectID(serviceCategory string, innerParam common.InnerParam) bool {
	return util.InteractiveMode && innerParam.Position == string(model.Path) && innerParam.GetParamName() == model.ApiParamProjectId &&
		!isSpecialCategory(serviceCategory)
}

// 自动补全projectID值
func completeProjectIDValue(compCtx *model.Context, regionValue *common.InputParam) []prompt.Suggest {
	paramSlice := make([]prompt.Suggest, 0)
	promptProjectIDs = map[string]string{}
	if err := buildPromptProjectIdProfile(compCtx, regionValue); err != nil || compCtx.Command.Profile == nil || compCtx.Command.Profile.IsValid() != nil {
		return paramSlice
	}
	projectIds := GetProjectIdsFromRemote(compCtx, regionValue)
	for projectId, projectName := range projectIds {
		paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + model.ApiParamProjectId + util.EqualSign + strconv.Quote(projectId), Description: "ProjectName: " + projectName})
		promptProjectIDs[projectId] = regionValue.Value
	}
	sortPromptSuggest(paramSlice)
	return paramSlice
}

// 根据用户入参构建用于获取项目id的配置项
func buildPromptProjectIdProfile(compCtx *model.Context, regionValue *common.InputParam) error {
	if compCtx.Command.Profile != nil && compCtx.Command.Profile.IsValid() == nil {
		return nil
	}
	getProjectIdCtx := model.NewMiddleContext(compCtx.Command.Conf, &config.Profile{Region: regionValue.Value})
	getProjectIdCtx.Command.HasProjectIdParam = true
	getProjectIdCtx.Command.SetAutoComplete(true)
	if err := buildCtxParam(compCtx, getProjectIdCtx); err != nil {
		return err
	}
	if err := buildTempProfileByParams(getProjectIdCtx); err != nil {
		return err
	}
	compCtx.Command.Profile = getProjectIdCtx.Command.Profile
	return nil
}

// 将入参的profile，mode放到获取project的context的option参数中；将Auth参数放到Ctx.AuthParams中，方便后续分情况处理
func buildCtxParam(compCtx, getProjectIdCtx *model.Context) error {
	var err error
	options := []string{config.ProfileOldParam, config.ModeOldParam}
	for index, reservedParams := range [][]string{options, model.GetCertifySysParams()} {
		for _, param := range reservedParams {
			paramKey, paramValue := config.GetReservedParamValue(compCtx.InputParams, param)
			if paramKey == util.NullString {
				continue
			}
			paramValue.Value = util.UnquoteValue(paramValue.Value)
			err = compCtx.ParseCustomParamValue(paramValue, paramKey)
			if err != nil {
				return err
			}
			if paramValue.Value == util.NullString {
				continue
			}
			if index == 0 {
				getProjectIdCtx.Options[paramKey] = paramValue
			} else if index == 1 {
				getProjectIdCtx.AuthParams[paramKey] = paramValue
			}
		}
	}
	return nil
}

// 自动补全时提示参数的value值选项，包括：bool类型，枚举类型，默认值
func getParamValueFromYaml(param common.InnerParam, paramPrefix string) []prompt.Suggest {
	paramSlice := make([]prompt.Suggest, 0)
	if param.ParamType == string(model.BooleanType) {
		paramSlice = []prompt.Suggest{{Text: paramPrefix + util.FalseStr}, {Text: paramPrefix + util.TrueStr}}
	} else if len(param.EnumValue) > 0 {
		for _, value := range param.EnumValue {
			if enumStr, err := util.InterfaceToString(param.GetParamName(), value); err == nil {
				paramSlice = append(paramSlice, prompt.Suggest{Text: paramPrefix + strconv.Quote(enumStr)})
			}
		}
	} else if param.Default != nil {
		if enumStr, err := util.InterfaceToString(param.GetParamName(), param.Default); err == nil {
			if model.GetRowParamType(param.ParamType) == string(model.StringType) {
				paramSlice = append(paramSlice, prompt.Suggest{Text: paramPrefix + strconv.Quote(enumStr)})
			} else {
				paramSlice = append(paramSlice, prompt.Suggest{Text: paramPrefix + enumStr})
			}
		}
	}
	sortPromptSuggest(paramSlice)
	return paramSlice
}

func isNeedChangeDescription(param common.InnerParam, category string) bool {
	name := param.GetParamName()
	return name == config.ProjectIdOldParam ||
		(name == model.ApiParamProjectId && param.Position == string(model.Path) && !isSpecialCategory(category))
}

// ParseAutoCompletionForBash bash环境获取命令行输入信息
func ParseAutoCompletionForBash() *Complete {
	return ParseCompletion(os.Getenv(util.CompLine), os.Getenv(util.CompPoint))
}

// ParseCompletion 解析命令行输入信息并对参数做预处理
func ParseCompletion(line, point string) *Complete {
	if line == util.NullString {
		return nil
	}

	compPoint, err := strconv.Atoi(point)

	if err != nil {
		return nil
	}

	if compPoint >= len(line) {
		compPoint = len(line)
	}

	args := parseLineForAutoCompletion(line, compPoint)
	allArgsLen := len(args)
	if allArgsLen == 0 {
		return nil
	} else if allArgsLen == 1 {
		return &Complete{}
	}
	current := args[allArgsLen-1]
	args = args[:allArgsLen-1]

	// 将args中以"-"为前缀的参数放至参数列表
	var paramArgs []string
	for i := allArgsLen - 2; i >= 0; i-- {
		if strings.HasPrefix(args[i], util.ParamOnePrefix) {
			paramArgs = append(paramArgs, args[i])
			args = append(args[:i], args[i+1:]...)
		}
	}
	// 去除命令行中的cli name
	args = args[1:]
	return &Complete{
		CurrentArgs: current,
		Args:        args,
		Parameter:   paramArgs,
	}
}

// 解析命令行信息
func parseLineForAutoCompletion(line string, point int) []string {
	var param []rune
	args := make([]string, 0)
	var inQuote bool
	for index, char := range line[:point] {
		switch char {
		case ' ', '\t':
			if inQuote {
				param = append(param, char)
				continue
			}
			if len(param) != 0 {
				args = append(args, string(param))
			}
			param = nil
		case '"':
			param = append(param, char)
			if index == 1 && line[index-1] == '\\' {
				continue
			} else if index > 1 && line[index-1] == '\\' && line[index-2] != '\\' {
				continue
			}
			inQuote = !inQuote
		default:
			param = append(param, char)
		}
	}
	return append(args, string(param))
}
