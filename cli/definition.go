// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"github.com/c-bata/go-prompt"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
)

const (
	getAccountTokenApi     = "KeystoneCreateUserTokenByPassword/v3"
	exchangeTokenApi       = "KeystoneCreateScopedToken/v3"
	getAgTokenApi          = "KeystoneCreateAgencyToken/v3"
	getAssumeRoleAKSKApi   = "CreateTemporaryAccessKeyByAgency/v3"
	HeaderXDomainId        = "X-Domain-Id"
	HeaderXProjectId       = "X-Project-Id"
	itemInitIndex          = "1"
	objectParamPlaceholder = "key"
	apiParamDomainId       = "domain_id"
	promptDefaultMaxNum    = 10
	maxParamPrintCount     = 10
)

var (
	iamApiHost       []string
	defaultIamHost   = "iam.myhuaweicloud.com"                               // 可通过-ldflags -X注入,支持内网测试
	ecsAgencyAKSKUrl = "http://169.254.169.254/openstack/latest/securitykey" // 可通过-ldflags -X注入,支持内网测试
)

var (
	reqAuthHeader        = []string{config.XAuthTokenOldParam, util.HeaderAuth, util.HeaderSecurityToken}
	commonOptionsForHelp = []string{util.Help, util.Version, util.Debug, config.Interactive}
	// 需匿名处理的参数
	anonymousParams = []string{config.CliXAuthToken, config.CliPassword, config.CliAccessKey,
		config.CliSecretKey, config.CliSecurityToken}
)

var (
	cmdOperations = map[string]func(ctx *model.Context){
		model.VersionOperate:      system.ShowVersion,
		model.UpdateOperate:       system.UpdateCli,
		model.ConfigureOperate:    system.DoConfigureCmd,
		model.AutoCompleteOperate: system.DoAutoCompleteCmd,
		model.LogOperate:          system.DoLogCmd,
		model.TemplateOperate:     system.DoTemplate,
	}

	systemOperationSuggests = map[string]func() []prompt.Suggest{
		model.ConfigureOperate:    buildConfigureOperateSuggests,
		model.AutoCompleteOperate: buildAutoCompleteOperateSuggests,
		model.LogOperate:          buildLogOperateMap,
		model.TemplateOperate:     buildTemplateOperateSuggests,
	}

	// rootLevelParams 交互式模式初始状态下可提示的系统参数列表。
	// 排除仅限 configure 或认证场景使用的参数（region、AK/SK、Token、用户名密码、domain、project-id、auth-type），
	// 其余全局参数均在未选择云服务时即可提示。注意：不包含 --interactive，因为已在交互模式中。
	rootLevelParams = []string{
		// 基础能力
		util.Help, util.Debug,
		// 请求控制
		util.DryRun, util.Skeleton, config.CliEndpoint, config.CliSkipSecureVerify,
		// 输出控制
		config.CliOutput, util.CliQuery, util.CliOutputNum,
		// 凭据与配置
		config.ProfileOldParam, config.ModeOldParam,
		config.CliJsonInput,
		// 超时与重试
		config.ConnectTimeoutOldParam, config.ReadTimeoutOldParam, config.RetryCountOldParam,
		// 委托认证
		config.CliAgDomainId, config.CliAgDomainName, config.CliAgName, config.CliSourceProfile,
		// 轮询
		config.CliWaiter,
	}
)
