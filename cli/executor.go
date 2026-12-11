// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/system"
	"hwcloudcli/util"
)

func constructCommand(ctx *model.Context) (*common.InputParam, error) {
	// 获取region的值
	regionValue, regionKey, err := getRegionForYaml(ctx)
	if err != nil {
		return regionValue, err
	}
	if err = isRegionValid(ctx.Command, regionValue.Value, regionKey); err != nil {
		return regionValue, err
	}
	if err = resource.GetMetaReader().GetApiDetails(ctx.Command); err != nil {
		return regionValue, err
	}
	// yaml不以region区分,则无法从中获取host,需要手动赋值来自于endpoints的command.host
	ctx.Command.Request.HostList = ctx.Command.HostList
	ctx.Command.SetServiceCustomOperation()
	return regionValue, nil
}

// 获取region参数；cli-region优先；region次之；没有region相关参数时获取cli-profile参数值，profile次之；都没有的时候读取当前profile的region值
// string返回值：cli-region标识其来自于命令行中的--cli-region；空字符串标识其来自于配置项；region标识其来自于命令行中的--region
func getRegionForYaml(ctx *model.Context) (*common.InputParam, string, error) {
	params := ctx.InputParams
	regionKey, regionValue := config.GetReservedParamValueAndWarning(params, config.RegionOldParam)
	if regionKey == config.CliRegion && (regionValue.Value != util.NullString || !ctx.Command.GetAutoComplete()) {
		// 命令中有cli-region时,直接返回cli-region的值,并返回region的paramKey(cli-region),方便校验region时的错误提示
		err := ctx.ParseCustomParamValue(regionValue, regionKey)
		return regionValue, regionKey, err
	}
	if regionKey == config.RegionOldParam {
		if ctx.Command.GetAutoComplete() || ctx.Command.GetHelp() || ctx.Command.GetSkeleton() {
			// 自动补全时,无cli-region参数的情况下,直接返回当前接口中的region值
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
		regionConflictApi, customizeBodyApi := model.IsSpecialServiceApi(ctx.Command.Service, ctx.Command.Operation)
		if !regionConflictApi {
			regionValue.ParamPosition = common.SysAndApiPosParam
			// 非特殊接口则不询问用户参数位置归属,直接返回region的值,并返回region的paramKey(region),方便校验region时的错误提示
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
		if err := model.IsInCustomizeBody(regionValue, config.RegionOldParam, customizeBodyApi); err != nil {
			return regionValue, regionKey, err
		}
		if regionValue.ParamPosition == common.SystemPosParam || regionValue.ParamPosition == common.SysAndApiPosParam {
			// 特殊接口,经用户确认将region同时作为系统参数 或 系统参数和接口参数,则返回当前region,并返回region的paramKey(region/cli-region),避免transformParam()时再次询问用户,方便校验region时的错误提示
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
	}
	// 参数中没有cli-region & region,或特殊接口时region经用户确认为接口参数,则需要从profile里获取region信息,并返回空字符串,方便校验region时的错误提示
	err := ctx.Command.SetApiCustomProfile(params, config.RegionOldParam)
	if err != nil {
		if ctx.Command.GetHelp() || ctx.Command.GetSkeleton() {
			return &common.InputParam{}, util.NullString, nil
		}
		return &common.InputParam{}, util.NullString, util.UseTagError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIPS))
	}
	return &common.InputParam{Value: ctx.Command.Conf.CustomProfile.Region, IsEncrypt: false, IsCustom: false, HasParsed: true}, util.NullString, nil
}

func restInvoke(preRequest *model.CLIRequest, debugPreRequest *model.CLIDebugRequest, profile *config.Profile, write io.Writer) (*http.Response, error) {
	if len(preRequest.HostList) != len(debugPreRequest.HostList) || len(preRequest.HostList) != len(preRequest.AuthMode) {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, "host build error"))
	}
	if isDryRun() {
		return handleDryRun(preRequest, debugPreRequest, profile, write)
	}
	return model.SendCLIRequest(preRequest, &model.RequestSendConfig{
		Profile:     profile,
		AuthMode:    profile.AuthMode,
		RetryCount:  profile.RetryCount,
		IsTargetApi: true,
	})
}

// handleDryRun 在dry-run模式下构造请求并展示,不实际发送
func handleDryRun(preRequest *model.CLIRequest, debugPreRequest *model.CLIDebugRequest, profile *config.Profile, write io.Writer) (*http.Response, error) {
	var err error
	var body io.Reader
	var req *http.Request
	var urlStr string
	var debugUrl string
	for i, host := range preRequest.HostList {
		body, err = model.FormatRequestBody(preRequest.Body)
		if err != nil {
			return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, err.Error()))
		}
		urlStr = model.ConstructUrl(preRequest.Scheme, host, preRequest.Path, preRequest.Query)
		debugUrl = model.ConstructUrl(preRequest.Scheme, debugPreRequest.HostList[i], debugPreRequest.Path, debugPreRequest.Query)
		if req, err = http.NewRequest(strings.ToUpper(preRequest.Method), urlStr, body); err != nil {
			return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, model.CutErrorUrl(err)))
		}
		buildReqCookies(preRequest.Cookie, req)
		buildReqContentType(preRequest, req)
		for itemKey, itemValue := range preRequest.Headers {
			req.Header.Add(itemKey, valueForDryRun(itemValue))
		}
		if preRequest.XApiExplorerAuth {
			if err = model.GetCred(req, profile, preRequest.AuthMode[i]); err != nil {
				util.DebugAndLog(err.Error())
				continue
			}
		}
		buildRequestWhenDryRun(req, preRequest, debugUrl, write)
		return nil, nil
	}
	return nil, err
}

// 判断是否是dry-run模式
func isDryRun() bool {
	return util.DryRunMode
}

func isServerError(statusCode int) bool {
	return statusCode >= 500 && statusCode < 600
}

func processResponse(rsp *http.Response, ctx *model.Context) error {
	if rsp == nil {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR)))
	}
	util.CLIDebug(fmt.Sprintf("API response status code is %v.", rsp.StatusCode))
	util.RecordRequestId(rsp, true)
	bodyStr, err := getResponseBodyStr(rsp)
	if err != nil {
		return err
	}
	contentType := util.GetContentType(rsp)
	if strings.Contains(contentType, model.XmlContentType) {
		var bodyJson string
		if bodyJson, err = util.ConvertXMLtoJson(bodyStr); err != nil {
			util.Warnln(util.CliTagError(util.GetMessageWithTwoParam(util.MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, model.TagXml, err.Error())))
			fmt.Println(bodyStr)
			return nil
		}
		bodyStr = bodyJson
	} else if util.IsFileContentType(contentType) {
		return util.HandleFileResponse(rsp)
	}
	if util.IsSuccess(rsp.StatusCode) {
		doOutput(bodyStr, rsp, ctx)
		return nil
	}
	if isServerError(rsp.StatusCode) || strings.Contains(contentType, util.HtmlContentType) {
		// 避免错误信息打印过长，字符串长度超过2000时，将错误信息打印到日志文件中
		if len(bodyStr) > 2000 {
			util.CliLogError(bodyStr)
			return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_RESPONSE_FAILED_AND_STATUS_CODE_TIPS, strconv.Itoa(rsp.StatusCode)))
		}
		util.CliLogErrorAndPrintln(ctx.Write, bodyStr)
		return nil
	}
	if bodyStr == util.NullString {
		return nil
	}
	if contentType == util.NullString {
		util.CliLogErrorAndPrintln(ctx.Write, bodyStr)
	} else {
		processFailedRespBodyAndErrInfo(ctx, bodyStr)
	}
	return nil
}

func getResponseBodyStr(rsp *http.Response) (string, error) {
	if rsp == nil || rsp.Body == nil {
		return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED,
			util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR)))
	}
	originalBody := rsp.Body
	defer func() {
		if err := originalBody.Close(); err != nil {
			util.CLIDebug("Failed to close response body: " + err.Error())
		}
	}()
	bodyByte, err := io.ReadAll(originalBody)
	if err != nil {
		return util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error()))
	}
	// 把response的body内容重新写入，供后续读取
	rsp.Body = io.NopCloser(bytes.NewBuffer(bodyByte))
	return string(bodyByte), nil
}

func doOutput(result string, rsp *http.Response, ctx *model.Context) {
	if ctx.Command.HandleAfterRequest != nil {
		ctx.Command.HandleAfterRequest(result, rsp, ctx)
	} else {
		util.ProcessOutput(result, ctx.Command.Output, ctx.Write)
	}
}

func processServiceCommand(ctx *model.Context) {
	// 入参中移除某些参数(--dryrun,--skeleton)
	removeSystemParam(ctx.InputParams, util.ParamPrefix+util.DryRun, util.ParamPrefix+util.Skeleton)
	originOperation := ctx.Command.Operation
	if !checkServiceAndOperation(ctx) {
		return
	}
	regionValue, err := constructCommand(ctx)
	if err != nil {
		util.Errorln(err)
		return
	}
	// 存在"--help"时,help优先
	if ctx.Command.GetHelp() {
		printHelpInfo(ctx.Command, ctx.Write)
		return
	}
	if ctx.Command.GetSkeleton() {
		generateSkeletonInfo(ctx.Command)
		return
	}

	if err = BuildCLIContext(ctx, regionValue); err != nil {
		util.Errorln(err)
		// 根据用户命令行中传入的接口名中是否有版本号，判断提示中是否添加版本信息
		if len(ctx.Command.Operation) >= len(originOperation) {
			fmt.Println()
			util.Infoln(util.GetMessageWithThreeParam(util.MSG_API_HELP_TIPS, util.CliShortName, ctx.Command.Service,
				ctx.Command.Operation[:len(originOperation)]))
		}
		return
	}
	execute(ctx, regionValue)
}

func interactiveCommand(write io.Writer) {
	if util.InteractiveMode {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_COMMAND_CAN_NOT_EXECUTE_IN_INTERACTIVE_MODE_ERROR)))
		return
	}
	util.InteractiveMode = true
	execPrompt(write)
}

func ProcessCommand(ctx *model.Context, inputCmd []string) {
	// 不再支持OBS云服务命令,提示用户使用OBS命令行工具obsutil
	if len(inputCmd) >= 2 && strings.EqualFold(inputCmd[1], "obs") {
		util.Warnln(util.GetMessage(util.MSG_OBS_MIGRATE_TIPS))
		return
	}

	// 处理hcopen组合命令（hcopen非云服务，需在服务解析前路由）
	if isHcopenSupportCommand(inputCmd) {
		handleHcopenCommand(inputCmd)
		return
	}

	ctx.Write = os.Stdout
	// 版本查询参数--version，复用系统命令version的输出逻辑
	if isVersionRequest(inputCmd) {
		ctx.Command.Service = model.VersionOperate
		system.ShowVersion(ctx)
		return
	}
	// 判断是否进入交互式模式
	if util.IsElemInSliceIgnoreCase(util.ParamPrefix+config.Interactive, inputCmd) {
		interactiveCommand(ctx.Write)
		return
	}

	// 根据入参构造command对象，并将入参转为map类型
	inputParams, err := buildInputParamMapAndCommand(ctx.Command, inputCmd)
	if err != nil {
		util.Errorln(err)
		return
	}

	// 处理cce组合命令
	if isCceSupportCommand(inputCmd) {
		handleCceCommand(ctx, inputParams, inputCmd)
		return
	}

	// 移除某些参数(--debug,-y,--help)
	removeSystemParam(inputParams, util.ParamPrefix+util.Debug, util.ParamYes, util.ParamPrefix+util.Help)
	ctx.InputParams = inputParams

	if cmdNeedSendReq(ctx.Command) {
		// 构建ClientSkpSecureVerify并删除参数--cli-skip-secure-verify便于后续处理
		if err = model.BuildSkpSecureVerify(ctx.Command, ctx.InputParams); err != nil {
			util.Errorln(err)
			return
		}
		// 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
		if err = model.CheckTimeoutParams(ctx); err != nil {
			util.Errorln(err)
			return
		}
	}

	// 提示用户更新工具
	promptUpdate()
	if ctx.Command.Service == util.NullString {
		if !ctx.Command.GetHelp() && len(inputParams) > 0 {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, model.BuildInvalidParamMess(inputParams))))
		} else {
			SystemHelp(ctx)
		}
		return
	}
	if operationFunc, ok := cmdOperations[strings.ToLower(ctx.Command.Service)]; ok {
		ctx.Command.Service = strings.ToLower(ctx.Command.Service)
		util.SetCliLoggerFormat(ctx.Command.Service, util.NullString)
		operationFunc(ctx)
		return
	}
	processServiceCommand(ctx)
}

// isVersionRequest 判断首个参数是否为 --version。
// 仅检查首个参数，避免与业务 API 中同名的 --version 参数冲突；
// version 子命令仍走原有命令路径，保持 version --help 等行为不变。
func isVersionRequest(inputCmd []string) bool {
	if len(inputCmd) < 2 {
		return false
	}
	return strings.EqualFold(inputCmd[1], util.ParamPrefix+util.Version)
}

const promptReleaseTimeout = 10 * time.Second

var lookupLatestVersion = system.GetLatestVersion

func promptUpdate() {
	if util.InteractiveMode || !config.IsAlreadyTimeOut() {
		return
	}
	previousRead := config.TimeoutMap[config.ReadTimeoutOldParam]
	previousConnect := config.TimeoutMap[config.ConnectTimeoutOldParam]
	config.TimeoutMap[config.ReadTimeoutOldParam] = promptReleaseTimeout
	config.TimeoutMap[config.ConnectTimeoutOldParam] = promptReleaseTimeout
	previousDebug := util.DebugMode
	util.DebugMode = false
	defer func() {
		util.DebugMode = previousDebug
		config.TimeoutMap[config.ReadTimeoutOldParam] = previousRead
		config.TimeoutMap[config.ConnectTimeoutOldParam] = previousConnect
	}()
	if latestVersion, err := lookupLatestVersion(); err == nil && util.IsVersionNewer(util.CliVersion, latestVersion) {
		util.Warnln(util.GetMessageWithThreeParam(util.MSG_CAN_UPDATE_TIPS, util.CliShortName, util.CliFullName, latestVersion))
	}
	// 查询失败也记下时间戳，避免后续每条命令都再等一次超时。
	config.SaveTimeRecord()
}

func cmdNeedSendReq(cmd *model.Command) bool {
	notNeedSkpParamOperateList := []string{model.VersionOperate, model.AutoCompleteOperate, model.LogOperate}
	if util.IsElemInSliceIgnoreCase(cmd.Service, notNeedSkpParamOperateList) {
		return false
	}
	// configure的sso且非help命令时，涉及发送请求
	if strings.EqualFold(cmd.Service, model.ConfigureOperate) {
		return !cmd.GetHelp() && strings.EqualFold(cmd.Operation, config.SsoOperation)
	}
	// template、update且非help命令时，涉及发送请求
	if strings.EqualFold(cmd.Service, model.TemplateOperate) || strings.EqualFold(cmd.Service, model.UpdateOperate) {
		return !cmd.GetHelp()
	}
	return true
}

// 根据入参构造command
func buildCommand(cmd *model.Command, inputCmd []string) []string {
	if len(inputCmd) <= 1 {
		return []string{}
	}
	if model.IsParam(inputCmd[1]) || model.IsNoValueParam(inputCmd[1]) {
		return inputCmd[1:]
	}
	cmd.Service = inputCmd[1]
	if len(inputCmd) > 2 {
		if model.IsParam(inputCmd[2]) || model.IsNoValueParam(inputCmd[2]) {
			return inputCmd[2:]
		}
		cmd.Operation = inputCmd[2]
		if len(inputCmd) > 3 {
			return inputCmd[3:]
		}
	}
	return []string{}
}

// 根据入参构建command对象，并将入参转为map类型
func buildInputParamMapAndCommand(cmd *model.Command, inputCmd []string) (common.InputParams, error) {
	params := buildCommand(cmd, inputCmd)
	inputParams, err := buildInputParams(cmd, params)
	return inputParams, err
}

// SetCliLogger 初始化CliLog对象
func SetCliLogger() error {
	logConfig, err := config.GetLogConfig()
	if err != nil {
		if err.Error() != util.GetMessageWithOneParam(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR, util.CliShortName) {
			return err
		}
		logConfig = util.NewDefaultLogger(common.GetLogPath())
	} else {
		if logConfig.MaxFileSize > config.MaxFileSizeValue || logConfig.MaxFileSize < config.MinFileSizeValue {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_LOG_MAX_FILE_SIZE_TOO_LARGE_ERROR, util.CliShortName))
		}
		logConfig.Path = common.GetLogPath()
	}
	util.NewCliLogger(logConfig)
	return nil
}
