// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
)

func optionHelp(write io.Writer, flag bool) {
	params := commonOptionsForHelp
	if flag {
		params = getSysParams()
		util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_OPTIONS_TIPS))
	} else {
		util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_COMMON_OPTIONS_TIPS))
	}
	reservedParamOptions := config.GetSysParamDescTip()

	for _, param := range params {
		if util.IsElemInSlice(param, config.GetExpiredParams()) {
			continue
		}
		val, ok := reservedParamOptions[param]
		if !ok {
			val = param
		}
		for i, m := range strings.Split(val, util.NewlineSeparator) {
			if i == 0 {
				util.NoteWithOutLineWrap(write, fmt.Sprintf("  %-26s", util.ParamPrefix+param))
			} else {
				util.NoteWithOutLineWrap(write, fmt.Sprintf("  %-26s", util.NullString))
			}
			util.WritePrint(write, "%s\n", m)
		}
	}
}

// 构建系统参数
func getSysParams() []string {
	return []string{util.Help, util.Version, util.Debug, util.DryRun, util.Skeleton, config.Interactive, config.CliRegion,
		config.CliEndpoint, config.CliAccessKey, config.CliSecretKey, config.CliXAuthToken,
		config.CliSecurityToken, config.CliUserName, config.CliPassword, config.CliDomain, config.CliDomainId,
		config.CliProjectId, config.CliProfile, config.CliMode, config.CliJsonInput, config.CliConnectTimeout,
		config.CliReadTimeout, config.CliRetryCount, config.CliOutput, util.CliQuery, util.CliOutputNum,
		config.CliSkipSecureVerify, config.CliAgDomainId, config.CliAgDomainName, config.CliAgName, config.CliSourceProfile,
		config.CliWaiter, config.CliAuthType, config.CliXProjectId}
}

// 提示可用服务列表
func displayAvailableServices(ctx *model.Context) {
	util.WritePrint(ctx.Write, "%s\n", util.GetMessage(util.MSG_AVAILABLE_SERVICES_TIPS))
	serviceDefinitionList, err := resource.GetMetaReader().GetAllServices()
	if err != nil {
		util.Errorln(err)
		return
	}
	services := removeDupService(serviceDefinitionList)
	sort.Strings(services)
	if err = sliceColumnPrint(ctx.Write, services); err != nil {
		for _, serviceStr := range services {
			util.WritePrint(ctx.Write, "%s%s\n", util.SpaceStr, serviceStr)
		}
	}
}

// SystemHelp 系统级帮助信息
func SystemHelp(ctx *model.Context) {
	config.ShowCliInfo(ctx.Write)
	if !ctx.Command.GetHelp() {
		printLogo(ctx.Write)
	}
	tip := util.GetMessage(util.MSG_USAGE_TIPS)
	command := util.SpaceStr + util.CliShortName + " [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]"
	simple := util.GetMessage(util.MSG_SIMPLE_TIPS)
	simpleDetail := util.SpaceStr + util.CliShortName + " ECS NovaListServers --cli-region=xxx"
	util.WritePrint(ctx.Write, "%s\n%s\n\n%s\n%s\n\n", tip, command, simple, simpleDetail)

	if ctx.Command.GetHelp() {
		optionHelp(ctx.Write, ctx.Command.GetHelp())
		util.WritePrint(ctx.Write, "\n%s\n", util.GetMessage(util.MSG_SYSTEM_COMMAND_TIPS))
		for _, systemCommandSuggest := range buildSystemCommandSuggest() {
			util.NoteWithOutLineWrap(ctx.Write, fmt.Sprintf("  %-20s", systemCommandSuggest.Text))
			util.WritePrint(ctx.Write, "%s\n", systemCommandSuggest.Description)
		}
		util.WritePrint(ctx.Write, util.NewlineSeparator)
		displayAvailableServices(ctx)
	} else {
		util.WritePrint(ctx.Write, "%s\n", util.GetMessage(util.MSG_SYSTEM_COMMAND_TIPS))
		util.NoteWrite(ctx.Write, util.SpaceStr+strings.Join(model.GetSysCommand(), util.OneSpaceStr+util.VerticalLine+util.OneSpaceStr)+util.NewlineSeparator)
		optionHelp(ctx.Write, ctx.Command.GetHelp())
		util.WritePrint(ctx.Write, "%s", util.NewlineSeparator)
		displayAvailableServices(ctx)
		util.WritePrint(ctx.Write, "%s", util.NewlineSeparator)
		util.InfoWrite(ctx.Write, util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_FIRST_TIPS, util.CliShortName))
		util.WritePrint(ctx.Write, "%s", util.NewlineSeparator)
		util.InfoWrite(ctx.Write, util.GetMessageWithThreeParam(util.MSG_CLI_HELP_TIPS, util.CliShortName, util.CliFullName, util.CliShortName))
	}
	util.InfoWrite(ctx.Write, fmt.Sprintf("\n%s\n", util.GetMessageWithOneParam(util.MSG_GET_MORE_INFORMATION_TIPS, util.GetSupportUrl(util.HomeSupport))))
}

// 打印logo
func printLogo(write io.Writer) {
	util.PrintCLILogo(write)
}

// 判断句尾是否有句号
func hasEndSymbol(line string) bool {
	return strings.HasSuffix(line, util.Separator) || strings.HasSuffix(line, "。")
}

func getUsage(param common.InnerParam, serviceCategory, symbol string) string {
	usageArr := strings.Split(strings.Trim(param.Usage, util.NewlineSeparator), util.NewlineSeparator)
	var usage bytes.Buffer
	var buffer bytes.Buffer
	for index, desc := range usageArr {
		buffer.Reset()
		desc = strings.TrimSpace(desc)
		if desc == util.NullString || desc == ">" {
			continue
		}
		if index == 0 {
			buffer.WriteString(desc)
			if !hasEndSymbol(desc) {
				buffer.WriteString(symbol)
			}
			buffer.WriteString(additionalInfoForUsage(param))
		} else {
			buffer.WriteString(util.FourSpaceStr + desc)
		}
		usage.WriteString(buffer.String())
		if index < len(usageArr)-1 {
			usage.WriteString(util.NewlineSeparator)
		}
	}
	paramUsage := usage.String()
	if isNeedChangeDescription(param, serviceCategory) {
		if paramUsage != util.NullString && !hasEndSymbol(paramUsage) {
			paramUsage += symbol
		}
		paramUsage += getRegionOrProjectUsage(config.CliProjectId)
	}
	return paramUsage
}

// 给参数的描述信息添加附加信息:当参数名称中有数组占位符或自定义参数的占位符时,提示参数的输入格式。
func additionalInfoForUsage(param common.InnerParam) string {
	if util.IsElemInSlice(util.ParamObject, param.Name) || util.IsElemInSlice(util.ParamArray, param.Name) {
		formatStr := util.NullString
		objectIndex := 1
		for index, split := range param.Name {
			if split == util.ParamObject {
				formatStr += objectParamPlaceholder + strconv.Itoa(objectIndex)
				objectIndex++
			} else if split == util.ParamArray {
				formatStr += itemInitIndex
			} else {
				formatStr += split
			}
			if index < len(param.Name)-1 {
				formatStr += util.Separator
			}
		}
		return util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIPS, formatStr)
	}
	return util.NullString
}

// 获取参数的约束信息:按 ParamType 分发输出对应约束,与 model/check.go 的类型校验一致, 保证按输出约束取值必过本地校验。
//   - string/file: MinLength/MaxLength/Pattern/EnumValue(check 在 IsStringValueValid 校验长度/枚举);
//   - integer/number/float: Minimum/Maximum/EnumValue(check 在 IsIntegerValueValid/IsFloatValueValid 校验范围/枚举),
//     转换工具按类型填充未定义哨兵: integer 为 int32/int64 极值, number/float 为 ±math.MaxFloat64;
//   - array: MinItems/MaxItems(check 不校验,属元数据定义的合规约束);
//   - 其他类型(boolean/object 等): 无附加约束。
//
// 枚举由本函数以 EnumValue:[a|b|c] 形式统一输出。无约束时返回空串;
// 有约束时返回以"取值约束:"/"Value constraints:"开头的字符串,标签随语言切换。
func getConstraints(param common.InnerParam) string {
	var subMessages []string
	switch param.ParamType {
	case string(model.StringType), string(model.FileType):
		subMessages = addStringConstraints(param)
	case string(model.IntegerType), string(model.NumberType), string(model.FloatType):
		subMessages = addNumericConstraints(param)
	default:
		if strings.HasPrefix(param.ParamType, string(model.ArrayType)) {
			subMessages = addItemsConstraints(param)
			rowType := model.GetRowParamType(param.ParamType)
			switch rowType {
			case string(model.StringType), string(model.FileType):
				subMessages = append(subMessages, addStringConstraints(param)...)
			case string(model.IntegerType), string(model.NumberType), string(model.FloatType):
				subMessages = append(subMessages, addNumericConstraints(param)...)
			}
		}
	}
	if len(subMessages) == 0 {
		return util.NullString
	}
	return util.OneSpaceStr + util.GetMessage(util.MSG_CONSTRAINT_PREFIX) + util.OneSpaceStr +
		strings.Join(subMessages, util.OneSpaceStr)
}

// appendConstraint 将非空的 "key:value" 约束追加到约束列表。
func appendConstraint(subMessages []string, key, val string) []string {
	if val == "" {
		return subMessages
	}
	return append(subMessages, fmt.Sprintf("%s:%s", key, val))
}

// addItemsConstraints 返回 array 类型的元素个数约束(MinItems/MaxItems)。
func addItemsConstraints(param common.InnerParam) []string {
	var subMessages []string
	if param.MinItems != 0 {
		subMessages = appendConstraint(subMessages, util.GetMessage(util.MSG_CONSTRAINT_MIN_ITEMS), strconv.FormatFloat(param.MinItems, 'f', -1, 64))
	}
	if param.MaxItems != 0 {
		subMessages = appendConstraint(subMessages, util.GetMessage(util.MSG_CONSTRAINT_MAX_ITEMS), strconv.FormatFloat(param.MaxItems, 'f', -1, 64))
	}
	return subMessages
}

// addStringConstraints 返回 string/file 类型的约束(MinLength/MaxLength/Pattern/EnumValue)。
func addStringConstraints(param common.InnerParam) []string {
	var subMessages []string
	if len(param.EnumValue) == 0 {
		if param.MinLength != 0 {
			subMessages = appendConstraint(subMessages, util.GetMessage(util.MSG_CONSTRAINT_MIN_LENGTH), strconv.FormatFloat(param.MinLength, 'f', -1, 64))
		}
		if param.MaxLength != 0 {
			subMessages = appendConstraint(subMessages, util.GetMessage(util.MSG_CONSTRAINT_MAX_LENGTH), strconv.FormatFloat(param.MaxLength, 'f', -1, 64))
		}
		if param.Pattern != util.NullString {
			subMessages = appendConstraint(subMessages, util.GetMessage(util.MSG_CONSTRAINT_PATTERN), param.Pattern)
		}
	}
	if enum := formatEnum(param); enum != util.NullString {
		subMessages = append(subMessages, enum)
	}
	return subMessages
}

// addNumericConstraints 返回 integer/number/float 类型的约束(Minimum/Maximum/EnumValue)。
func addNumericConstraints(param common.InnerParam) []string {
	var subMessages []string
	if len(param.EnumValue) == 0 {
		if !isUnsetNumericMinimum(param.Minimum) {
			subMessages = appendConstraint(subMessages, util.GetMessage(util.MSG_CONSTRAINT_MINIMUM), strconv.FormatFloat(param.Minimum, 'f', -1, 64))
		}
		if !isUnsetNumericMaximum(param.Maximum) {
			subMessages = appendConstraint(subMessages, util.GetMessage(util.MSG_CONSTRAINT_MAXIMUM), strconv.FormatFloat(param.Maximum, 'f', -1, 64))
		}
	}
	if enum := formatEnum(param); enum != util.NullString {
		subMessages = append(subMessages, enum)
	}
	return subMessages
}

// isUnsetNumericMinimum 判断下限是否为转换工具填充的未定义哨兵:
// integer 使用 int32/int64 最小值, number/float 使用 -math.MaxFloat64。
func isUnsetNumericMinimum(value float64) bool {
	return value == float64(math.MinInt32) || value == float64(math.MinInt64) || value == -math.MaxFloat64
}

// isUnsetNumericMaximum 判断上限是否为转换工具填充的未定义哨兵:
// integer 使用 int32/int64 最大值, number/float 使用 math.MaxFloat64。
func isUnsetNumericMaximum(value float64) bool {
	return value == float64(math.MaxInt32) || value == float64(math.MaxInt64) || value == math.MaxFloat64
}

// formatEnum 将枚举值格式化为 "EnumValue:[a|b|c]",无枚举时返回空串。
func formatEnum(param common.InnerParam) string {
	if len(param.EnumValue) == 0 {
		return util.NullString
	}
	name := param.GetParamName()
	var enums []string
	for _, enum := range param.EnumValue {
		if enumStr, err := util.InterfaceToString(name, enum); err == nil {
			enums = append(enums, enumStr)
		}
	}
	if len(enums) == 0 {
		return util.NullString
	}
	return fmt.Sprintf("%s:[%s]", util.GetMessage(util.MSG_CONSTRAINT_ENUM_VALUE), strings.Join(enums, util.VerticalLine))
}
func getRequired(param common.InnerParam) string {
	if param.Required {
		return "required"
	}
	return "optional"
}

func getRegionOrProjectUsage(name string) string {
	if name == config.CliProjectId {
		return util.GetMessage(util.MSG_PROJECT_ID_TIPS)
	}
	return util.GetMessage(util.MSG_REGION_ID_TIPS)
}

// AssociationService 当operation无效时给出关联性的提示
func AssociationService(write io.Writer, cmd *model.Command, operations *model.OperationList) {
	if operations == nil || operations.ApiList == nil || len(operations.ApiList) == 0 {
		return
	}
	split := strings.Split(cmd.Operation, util.RefSeparator)
	var serviceParamSlice []string
	for apiName := range operations.ApiList {
		if !strings.Contains(strings.ToLower(apiName), strings.ToLower(split[0])) {
			continue
		}
		serviceParamSlice = append(serviceParamSlice, apiName)
	}
	if len(serviceParamSlice) > 0 {
		fmt.Printf("%s\n\n", util.GetMessage(util.MSG_ASSOCIATION_OPERATIONS_TIPS))
		sort.Strings(serviceParamSlice)
		err := sliceColumnPrint(write, serviceParamSlice)
		if err != nil {
			for _, serviceParam := range serviceParamSlice {
				util.NoteWrite(write, util.SpaceStr+serviceParam)
			}
		}
		util.Infoln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_OPERATION_HELP_TIPS, util.CliShortName, cmd.Service)))
		return
	}
	util.Infoln(util.GetMessageWithTwoParam(util.MSG_SERVICE_HELP_TIPS, util.CliShortName, cmd.Service))
}

func printHelpInfo(cmd *model.Command, write io.Writer) {
	config.ShowCliInfo(write)
	if cmd.Service == util.NullString {
		return
	}
	if cmd.Operation == util.NullString {
		// service帮助信息
		printServiceUsage(cmd.Service, write)
		printServiceInfo(cmd.Service, write)
		printServiceOperations(cmd, write)
	} else {
		// operation帮助信息
		printServiceInfo(cmd.Service, write)
		printOperationDescription(cmd.Description, write)
		printOperationMethod(cmd.Request.Method, write)
		printOperationParams(cmd, write)
	}
}

func generateSkeletonInfo(cmd *model.Command) {
	if cmd.Service == util.NullString || cmd.Operation == util.NullString {
		return
	}
	if err := cmd.GenerateApiSkeleton(); err != nil {
		util.Errorln(err)
	}
}
