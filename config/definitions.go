// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"io"
	"time"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

const (
	DefaultStr               = "default"
	Ellipsis                 = "..."
	AccessKeyOldParam        = "access-key"
	SecretKeyOldParam        = "secret-key"
	stationEndpoint          = "www.huaweicloud.com" // 版权信息声明的站点域名
	SecurityTokenOldParam    = "security-token"
	JsonInputOldParam        = "jsonInput"
	DomainIdOldParam         = "domain-id"
	RegionOldParam           = "region"
	OutputRowsOldParam       = "output-rows"
	OutputColsOldParam       = "output-cols"
	OutputNumOldParam        = "output-num"
	LangOldParam             = "lang"
	ModeOldParam             = "mode"
	ProfileOldParam          = "profile"
	ProjectIdOldParam        = "project-id" // 系统参数 model包中定义的ApiParamProjectId为API中定义的项目ID参数
	UserNameOldParam         = "username"
	PasswordOldParam         = "password"
	DomainOldParam           = "domain"
	XAuthTokenOldParam       = "X-Auth-Token"
	ReadTimeoutOldParam      = "read-timeout"
	ConnectTimeoutOldParam   = "connect-timeout"
	RetryCountOldParam       = "retry-count"
	JsonFilterOldParam       = "json-filter"
	CustomOldParam           = "custom"
	CustomKeyOldParam        = "custom-key"
	Level                    = "level"
	MaxFileSize              = "max-file-size"
	MaxFileNum               = "max-file-num"
	RetentionPeriod          = "retention-period"
	TemplateId               = "template-id"
	DownloadPath             = "download-path"
	Interactive              = "interactive"
	CliAccessKey             = "cli-access-key"
	CliSecretKey             = "cli-secret-key"
	CliSecurityToken         = "cli-security-token"
	CliJsonInput             = "cli-jsonInput"
	CliDomainId              = "cli-domain-id"
	CliRegion                = "cli-region"
	OutputRowsParam          = "cli-output-rows"
	OutputColsParam          = "cli-output-cols"
	CliLang                  = "cli-lang"
	CliMode                  = "cli-mode"
	CliProfile               = "cli-profile"
	CliProjectId             = "cli-project-id"
	CliUserName              = "cli-username"
	CliPassword              = "cli-password"
	CliDomain                = "cli-domain"
	CliXAuthToken            = "cli-x-auth-token"
	CliReadTimeout           = "cli-read-timeout"
	CliConnectTimeout        = "cli-connect-timeout"
	CliRetryCount            = "cli-retry-count"
	CliAuthType              = "cli-auth-type"
	JsonFilterParam          = "cli-json-filter"
	CliCustom                = "cli-custom"
	CliCustomKey             = "cli-custom-key"
	CliEndpoint              = "cli-endpoint"
	CliWaiter                = "cli-waiter"
	CliOutput                = "cli-output"
	CliWarning               = "cli-warning"
	CliAgreePrivacyStatement = "cli-agree-privacy-statement"
	CliSkipSecureVerify      = "cli-skip-secure-verify"
	CliAgDomainId            = "cli-agency-domain-id"
	CliAgDomainName          = "cli-agency-domain-name"
	CliAgName                = "cli-agency-name"
	CliSourceProfile         = "cli-source-profile"
	CliSsoStartUrl           = "cli-sso-start-url"
	CliSsoRegion             = "cli-sso-region"
	CliSsoAccountName        = "cli-sso-account-name"
	CliSsoPermissionSetName  = "cli-sso-permission-set-name"
	CliOperate               = "cli-operate"
	CliXProjectId            = "cli-x-project-id"
	InitOperation            = "init"
	ListOperation            = "list"
	ShowOperation            = "show"
	DeleteOperation          = "delete"
	SetOperation             = "set"
	TestOperation            = "test"
	ClearOperation           = "clear"
	SsoOperation             = "sso"
	DownloadOperation        = "download"
	Description              = "Description"
	Params                   = "Params"
	Usage                    = "Usage"
	AvailableOperation       = "Available Operations"
	On                       = "on"
	Off                      = "off"
	Login                    = "login"
	Logout                   = "logout"
	projectIdRegexp          = "^[a-zA-Z0-9]{32}$"
	domainIdRegexp           = "^[a-zA-Z0-9]{16,32}$"
	Method                   = "Method"
	trademark                = "%s (v%s) - %s"
	expiresAt                = "expires_at"
	IndexInitValue           = -1
	DefaultReadTimeout       = 10
	DefaultConnectTimeout    = 5
	MinTimeout               = 1
	minRetryCount            = 0
	maxRetryCount            = 5
	maxCustomCountPerTime    = 20
	MinFileSizeValue         = 1
	MaxFileSizeValue         = 100
	CustomPrefix             = "custom."
	maxCustomParamKeyLen     = int(128)
)

var (
	IsGlobalService           = false
	CompleteCmd               = []string{On, Off}
	TemplateCmd               = []string{ListOperation, DownloadOperation}
	LogCmd                    = []string{SetOperation, ShowOperation}
	OutputFormatParams        = []string{OutputRowsOldParam, OutputColsOldParam, OutputNumOldParam, JsonFilterOldParam, CliOutput, util.CliQuery}
	IntTypeParams             = []string{CliReadTimeout, CliConnectTimeout, CliRetryCount, MaxFileSize, MaxFileNum, RetentionPeriod}
	BoolTypeParams            = []string{CliCustom, CliSkipSecureVerify, CliAgreePrivacyStatement, CliWarning}
	BoolValueList             = []string{util.TrueStr, util.FalseStr}
	DelegatingAuthentication  = []string{CliAgDomainId, CliAgDomainName, CliAgName}
	AgAuthentication          = []string{CliAgDomainId, CliAgDomainName, CliAgName, CliSourceProfile}
	AkSkAuthentication        = []string{AccessKeyOldParam, SecretKeyOldParam, SecurityTokenOldParam}
	AccountAuthentication     = []string{UserNameOldParam, PasswordOldParam, DomainOldParam}
	TokenAuthentication       = []string{XAuthTokenOldParam}
	SsoAuthentication         = []string{CliSsoStartUrl, CliSsoRegion, CliSsoAccountName, CliSsoPermissionSetName}
	OperateValueList          = []string{Login, Logout}
	legacyEncryptedLoadWarned = false // 用于标记同一个进程中是否已经提示过“识别到旧版本加密配置”的警告。
)

var (
	ConfigureInitRegExp = map[string]string{
		ProjectIdOldParam: projectIdRegexp,
		DomainIdOldParam:  domainIdRegexp,
	}

	ConfigureOperationHelpMap = map[string]func(io.Writer){
		InitOperation:   configureInitHelp,
		SetOperation:    configureSetHelp,
		ShowOperation:   configureShowHelp,
		ListOperation:   configureListHelp,
		DeleteOperation: configureDeleteHelp,
		TestOperation:   configureTestHelp,
		ClearOperation:  configureClearHelp,
		SsoOperation:    configureSsoHelp,
	}

	AKSKConfigureParamMessage = map[string]string{
		AccessKeyOldParam: "Access Key ID [required]: ",
		SecretKeyOldParam: "Secret Access Key [required]: ",
		RegionOldParam:    "Region: ",
	}

	ReservedParamLib = map[string]string{
		RegionOldParam:         CliRegion,
		AccessKeyOldParam:      CliAccessKey,
		SecretKeyOldParam:      CliSecretKey,
		UserNameOldParam:       CliUserName,
		PasswordOldParam:       CliPassword,
		DomainOldParam:         CliDomain,
		DomainIdOldParam:       CliDomainId,
		ProjectIdOldParam:      CliProjectId,
		ProfileOldParam:        CliProfile,
		ModeOldParam:           CliMode,
		JsonInputOldParam:      CliJsonInput,
		LangOldParam:           CliLang,
		SecurityTokenOldParam:  CliSecurityToken,
		OutputColsOldParam:     OutputColsParam,
		OutputRowsOldParam:     OutputRowsParam,
		OutputNumOldParam:      util.CliOutputNum,
		XAuthTokenOldParam:     CliXAuthToken,
		ReadTimeoutOldParam:    CliReadTimeout,
		ConnectTimeoutOldParam: CliConnectTimeout,
		RetryCountOldParam:     CliRetryCount,
		JsonFilterOldParam:     JsonFilterParam,
		CustomOldParam:         CliCustom,
		CustomKeyOldParam:      CliCustomKey,
	}

	configureParamsLen = map[string]int{
		AccessKeyOldParam:     20,
		SecretKeyOldParam:     40,
		SecurityTokenOldParam: 12744,
		XAuthTokenOldParam:    32000,
		ProfileOldParam:       64,
	}

	LogCheckOperations = map[string]func(paramKey string, paramValue *common.InputParam) error{
		Level:           checkLevel,
		MaxFileNum:      checkIntTypeParam,
		MaxFileSize:     checkMaxFileSize,
		RetentionPeriod: checkIntTypeParam,
	}

	levelParamMap = map[string]int{
		util.InfoLevel:    4,
		util.WarningLevel: 3,
		util.ErrorLevel:   2,
	}

	SystemParamValue = map[string]func() []string{
		Level:                    GetLevelList,
		CliMode:                  GetCheckModeList,
		CliLang:                  GetLangList,
		CliCustom:                GetBoolValueList,
		CliSkipSecureVerify:      GetBoolValueList,
		CliOutput:                GetOutputFormatList,
		util.CliOutputNum:        GetBoolValueList,
		CliAgreePrivacyStatement: GetBoolValueList,
		CliWarning:               GetBoolValueList,
	}

	TimeoutMap = map[string]time.Duration{
		ReadTimeoutOldParam:    DefaultReadTimeout * time.Second,
		ConnectTimeoutOldParam: DefaultConnectTimeout * time.Second,
	}
)

type Conf struct {
	Configuration   *configuration
	CustomProfile   *Profile
	GetErr          error
	LegacyEncrypted bool // 是否检测到旧版本(V1)加密配置文件
}

type Profile struct {
	ProfileName         string          `json:"name"`
	AuthMode            common.AuthMode `json:"mode"`
	AccessKeyId         string          `json:"accessKeyId"`
	SecretAccessKey     string          `json:"secretAccessKey"`
	SecurityToken       string          `json:"securityToken"`
	XAuthToken          string          `json:"xAuthToken,omitempty"`
	ExpiresAt           string          `json:"expiresAt,omitempty"`
	Region              string          `json:"region"`
	ProjectId           string          `json:"projectId"`
	DomainId            string          `json:"domainId"`
	CliSkipSecureVerify string          `json:"skipSecureVerify"`
	ReadTimeout         int             `json:"readTimeout"`
	ConnectTimeout      int             `json:"connectTimeout"`
	RetryCount          int             `json:"retryCount"`
	AgencyDomainId      string          `json:"agencyDomainId,omitempty"`
	AgencyDomainName    string          `json:"agencyDomainName,omitempty"`
	AgencyName          string          `json:"agencyName,omitempty"`
	CliSourceProfile    string          `json:"sourceProfile,omitempty"`
	CliCustom           Customs         `json:"customParam,omitempty"`
	SsoParam            *SsoParam       `json:"ssoParam,omitempty"`
	SsoAuth             *SsoAuth        `json:"ssoAuth,omitempty"`
	AuthType            string          `json:"authType,omitempty"`
	config              *configuration
}

type SsoParam struct {
	StartUrl          string `json:"startUrl,omitempty"`
	CliSsoRegion      string `json:"ssoRegion,omitempty"`
	AccountName       string `json:"accountName,omitempty"`
	PermissionSetName string `json:"permissionSetName,omitempty"`
}

type Customs map[string]*CustomValue

type CustomValue struct {
	Value       string `json:"value"`
	IsEncrypted bool   `json:"isEncrypted"`
}

type SsoAuth struct {
	ClientIdAndSecret *ClientIdAndSecret `json:"clientIdAndSecret,omitempty"`
	AccessTokenResult *AccessTokenResult `json:"accessTokenResult,omitempty"`
	AccountId         string             `json:"accountId,omitempty"`
	AgencyUrn         string             `json:"agencyUrn,omitempty"`
	StsToken          *StsToken          `json:"stsToken,omitempty"`
}

type StsToken struct {
	AccessKeyId     string `json:"accessKeyId,omitempty"`
	SecretAccessKey string `json:"secretAccessKey,omitempty"`
	SecurityToken   string `json:"securityToken,omitempty"`
	ExpiresAt       string `json:"expiresAt,omitempty"`
}

type ClientIdAndSecret struct {
	ClientId     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	ExpiresAt    string `json:"expiresAt,omitempty"`
}

type AccessTokenResult struct {
	AccessToken string `json:"accessToken,omitempty"`
	ExpiresAt   string `json:"expiresAt,omitempty"`
}

type configuration struct {
	Language        string    `json:"language"`
	AgreePrivacy    string    `json:"agreePrivacy,omitempty"`
	Warning         string    `json:"warning"`
	CurrentProfile  string    `json:"current,omitempty"`
	Profiles        []Profile `json:"profiles,omitempty"`
	LegacyEncrypted bool      `json:"-"` // 是否检测到旧版本(V1)加密配置（内存标记，不落盘）
}

// IsLegacyEncrypted 判断当前配置文件是否为旧版本(V1)加密格式
func (c *configuration) IsLegacyEncrypted() bool {
	return c != nil && c.LegacyEncrypted
}

// IsLegacyEncryptedConfig 判断profile所属配置是否为旧版本(V1)加密格式
func (p *Profile) IsLegacyEncryptedConfig() bool {
	return p.config != nil && p.config.IsLegacyEncrypted()
}

type ConfigManager struct {
	loader *Loader
	saver  *Saver
}

type LoadResult struct {
	Config *configuration
}

type InitParams struct {
	AccessKeyId     string
	SecretAccessKey string
	SecurityToken   string
	Region          string
}
