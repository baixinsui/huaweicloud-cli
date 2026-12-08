// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"encoding/json"
	"errors"
	"io"
	"os"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

func createDefaultConfiguration() *configuration {
	return &configuration{
		Language:     util.GetOsLang(),
		AgreePrivacy: GetAgreePrivacyByEnv(),
		Warning:      util.TrueStr,
	}
}

// GetAgreePrivacyByEnv 根据当前环境设置是否需要用户同意隐私声明:非CloudShell && HcloudTookit需要用户同意隐私声明
func GetAgreePrivacyByEnv() string {
	// CloudShell && HcloudTookit环境默认同意
	if util.CheckCloudShell() || util.CheckHcloudToolkit() {
		return util.TrueStr
	}
	return util.FalseStr
}

// GetProfile 获取指定的Profile
func (c *configuration) GetProfile(name string) (Profile, bool) {
	for _, pf := range c.Profiles {
		if pf.ProfileName == name {
			pf.config = c
			return pf, true
		}
	}
	return Profile{ProfileName: name, CliSkipSecureVerify: util.FalseStr, config: c}, false
}

func (c *configuration) getProfileIndex(name string) int {
	for index, pf := range c.Profiles {
		if pf.ProfileName == name {
			return index
		}
	}
	return IndexInitValue
}

func (c *configuration) addProfile(profile Profile) {
	profileIdx := c.getProfileIndex(profile.ProfileName)
	if profileIdx < 0 {
		c.Profiles = append(c.Profiles, profile)
		return
	}

	c.Profiles[profileIdx] = profile
}

func (c *configuration) isEmpty() bool {
	return len(c.Profiles) == 0
}

func NoConfigExistError(errMess string) bool {
	return errMess == util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)
}

func NoProfileExistError(errMess string) bool {
	return errMess == util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)
}

// GetAgreePrivacyByTimeRecord 用户本地配置文件中没有AgreePrivacy字段时,根据TimeRecord.json文件中的是否同意隐私声明给AgreePrivacy字段赋值
func GetAgreePrivacyByTimeRecord() string {
	if hasAgreePrivacy() {
		return util.TrueStr
	}
	return GetAgreePrivacyByEnv()
}

func (c *configuration) assignDefaultValue() bool {
	var saveFlag bool
	if c.AgreePrivacy == util.NullString {
		c.setAgreePrivacy(GetAgreePrivacyByTimeRecord())
		saveFlag = true
	}
	if c.Warning == util.NullString {
		c.setWarning(util.TrueStr)
		saveFlag = true
	}
	if c.Language == util.NullString {
		c.setLanguage(util.GetOsLang())
		saveFlag = true
	}
	for i, v := range c.Profiles {
		if v.ConnectTimeout == 0 {
			c.Profiles[i].ConnectTimeout = DefaultConnectTimeout
			saveFlag = true
		}
		if v.ReadTimeout == 0 {
			c.Profiles[i].ReadTimeout = DefaultReadTimeout
			saveFlag = true
		}
		if v.CliSkipSecureVerify == util.NullString {
			c.Profiles[i].CliSkipSecureVerify = util.FalseStr
			saveFlag = true
		}
	}
	return saveFlag
}

func deleteProfile(c *configuration, profileName string) {
	// 删除对应的Profile
	profileIdx := c.getProfileIndex(profileName)
	if profileIdx < 0 {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName)))
		return
	}
	c.Profiles = append(c.Profiles[:profileIdx], c.Profiles[profileIdx+1:]...)
	// 修改CurrentProfile的值
	if c.isEmpty() {
		c.setCurrentProfile(util.NullString)
	} else if profileName == c.CurrentProfile {
		// 将第一个profile设为当前的
		c.setCurrentProfile(c.Profiles[0].ProfileName)
	}
	if err := saveConfiguration(c); err != nil {
		util.Errorln(err)
		return
	}
	if c.isEmpty() {
		util.CliLogInfoAndInfoln(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS, profileName))
	} else {
		util.CliLogInfoAndInfoln(util.GetMessageWithTwoParam(util.MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, profileName, c.CurrentProfile))
	}
}

// ClearAllConfigure 删除所有配置项及其custom参数
func ClearAllConfigure() {
	if !util.IsPathExist(common.ConfigPath) {
		util.Infoln(util.GetMessage(util.MSG_NO_CONFIGURE_TO_CLEAR_TIPS))
		return
	}
	util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_CLEAR_CONFIGURE))
	deleteAll, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(err)
		return
	}
	if !deleteAll {
		util.Infoln(util.GetMessage(util.MSG_CANCELED_CLEAR_CONFIGURE))
		return
	}
	allCleared, err := removeAllConfigFiles()
	if err != nil {
		util.Errorln(err)
		return
	}
	if allCleared {
		util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CONFIGURE_DELETE_SUCCESS))
		return
	}
	util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CONFIG_CLEAR_FINISH_TIPS))
}

// 读取文件，根据文件类型封装
func readConfigureFile(filePath string, c *configuration) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return errors.New(handleStatConfigureError(err, filePath))
	}
	if info.Size() > util.MaxMetadataFileSize {
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, util.GetMessage(util.MSG_FILE_OVERSIZE_ERROR))))
	}
	configBytes, err := os.ReadFile(filePath)
	if err != nil {
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, util.HandleOpenOrReadAfterOsStatErr(err))))
	}
	if err = json.Unmarshal(configBytes, c); err != nil {
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, err.Error())))
	}
	return nil
}

// 处理读取配置文件时调用os.Stat方法的错误
func handleStatConfigureError(err error, filePath string) string {
	if os.IsPermission(err) {
		return util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)))
	} else if os.IsNotExist(err) {
		return util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)
	}
	return util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, err.Error())
}

// AskSkpSecureVerify 跟用户确认是否跳过SSL/TLS校验
func AskSkpSecureVerify(isConfig bool) (bool, error) {
	if isConfig {
		util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_CONFIG_SKIP_SECURE_VERIFY))
	} else {
		// 上报用户请求时，已屏蔽warning信息。但此处交互信息不应屏蔽
		util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_SKIP_SECURE_VERIFY))
	}
	skpValue, err := util.ReadUserConfirm()
	if err != nil {
		return skpValue, err
	}
	if !skpValue {
		util.Infoln(util.GetMessage(util.MSG_CANCELED_SKIP_SECURE_VERIFY))
	}
	return skpValue, nil
}

// SetGlobalVarsByConfigureAndCheck 配置文件读取失败时，使用默认值赋值全局环境变量
func (c *configuration) SetGlobalVarsByConfigureAndCheck(configureFlag bool) error {
	// 若configure的属性值取值错误且当前执行configure命令（如：修改或删除原配置文件）时，暂不报错，执行configure命令时处理
	err := c.checkAndSetLang(configureFlag)
	if err != nil {
		return err
	}
	if err = c.checkAndSetWarnMode(configureFlag); err != nil {
		return err
	}
	return c.checkAgreePrivacy(configureFlag)
}

func (c *configuration) checkAndSetLang(configureFlag bool) error {
	if util.IsElemInSlice(c.Language, GetLangList()) {
		util.SetMessageByLang(c.Language)
	} else if !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
			"language", util.BracketJoined(GetLangList()), util.CliShortName, CliLang))
	}
	util.SetLanguageVars(util.MsgLang)
	return nil
}

func (c *configuration) checkAndSetWarnMode(configureFlag bool) error {
	if util.IsElemInSlice(c.Warning, BoolValueList) {
		util.SetWarnMode(c.Warning)
		return nil
	}
	if !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
			"warning", util.BracketJoined(BoolValueList), util.CliShortName, CliWarning))
	}
	util.SetWarnMode(util.TrueStr)
	return nil
}

func (c *configuration) checkAgreePrivacy(configureFlag bool) error {
	if configureFlag || util.IsElemInSlice(c.AgreePrivacy, BoolValueList) {
		return nil
	}
	return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, CliAgreePrivacyStatement))
}

// ModifyAndSaveProfile 修改配置文件中的指定配置项并保存
func (c *configuration) ModifyAndSaveProfile(profile Profile) error {
	c.modifyAndSetCurrentProfile(profile)
	return saveConfiguration(c)
}

// 修改配置文件中的公共配置
func (c *configuration) modifyCommonConfig(paramMap common.InputParams) error {
	c.setLangByInputParam(paramMap)
	c.setAgreeByInputParam(paramMap)
	c.setWarningByInputParam(paramMap)
	return nil
}

func (conf *Conf) GetConfigurationErr() error {
	if conf.GetErr != nil {
		return conf.GetErr
	}
	if conf.Configuration == nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	}
	return nil
}

// GetProfileByConf 在Conf中获取指定name的profile信息，不存在时报错
func (conf *Conf) GetProfileByConf(name string) error {
	if err := conf.GetConfigurationErr(); err != nil {
		return err
	}
	if name == util.NullString {
		name = conf.Configuration.CurrentProfile
	}
	profile, ok := conf.Configuration.GetProfile(name)
	if !ok {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, name))
	}
	conf.CustomProfile = &profile
	return nil
}

// LoadCurrentProfile 加载当前的profile信息
func (conf *Conf) LoadCurrentProfile() error {
	if err := conf.GetConfigurationErr(); err != nil {
		return err
	}
	if len(conf.Configuration.Profiles) == 0 {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName))
	}
	profile, ok := conf.Configuration.GetProfile(conf.Configuration.CurrentProfile)
	if !ok {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR,
			conf.Configuration.CurrentProfile, util.CliShortName))
	}
	conf.CustomProfile = &profile
	return nil
}

// BuildSsoProfile 根据用户输入信息获取SSO Profile，并赋值SSO相关参数值
func (conf *Conf) BuildSsoProfile(paramMap common.InputParams, operate string) (*Profile, error) {
	var err error
	var p Profile
	var isProfileExit bool
	if err = conf.GetConfigurationErr(); err != nil && NoConfigExistError(err.Error()) {
		conf.CreateConfiguration()
	}
	if conf.GetErr != nil {
		return nil, conf.GetErr
	}
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileOldParam)
	if profileKey != util.NullString {
		p, isProfileExit = conf.Configuration.GetProfile(profileName.Value)
		if !isProfileExit {
			return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
		}
		if p.AuthMode != common.Sso {
			return nil, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_MODE_WRONG_ERROR, profileName.Value, string(p.AuthMode)))
		}
		// 用户重新登录需要重置相关认证信息
		p.ResetSsoAllAuth()
	} else {
		if operate == Logout {
			return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_MISSING_ERROR, CliProfile))
		}
		if p, err = conf.interactBuildSsoProfile(); err != nil {
			return nil, err
		}
	}
	// configure sso 命令在之前已经处理过cli-skip-secure-verify参数，此处不再交互
	ssvParamKey, ssvParamValue := GetReservedParamValue(paramMap, CliSkipSecureVerify)
	if err = p.SetSkpSecureVerify(ssvParamKey, ssvParamValue.Value, false); err != nil {
		return nil, err
	}
	p.ConnectTimeout = int(TimeoutMap[ConnectTimeoutOldParam].Seconds())
	p.ReadTimeout = int(TimeoutMap[ReadTimeoutOldParam].Seconds())
	return &p, p.IsValid()
}

func (conf *Conf) interactBuildSsoProfile() (Profile, error) {
	var err error
	var p Profile
	var isProfileExit bool
	// 限制修改配置项名称次数
	var name string
	name, err = getSsoParam("SSO profile name", "Input SSO profile name [required]:  ", true)
	if err != nil {
		return p, err
	}
	p, isProfileExit = conf.Configuration.GetProfile(name)
	// 校验配置项的模式是否为SSO
	if isProfileExit && p.AuthMode == common.Sso {
		util.ConfirmationWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_PROFILE_MODE_WRONG_TIPS, name))
		var isReWrite bool
		if isReWrite, err = util.ReadUserConfirm(); err != nil {
			return p, err
		}
		if !isReWrite {
			return p, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_CANCEL, util.CliShortName, name))
		}
	}

	p.AuthMode = common.Sso
	var url string
	url, err = getSsoParam("SSO start URL", "Input SSO start URL [required]:  ", true)
	if err != nil {
		return p, err
	}
	var ssoRegion string
	ssoRegion, err = getSsoParam("SSO region", "Input SSO region [required]:  ", true)
	if err != nil {
		return p, err
	}
	var region string
	region, err = getSsoParam("Region", "Input Region:  ", false)
	if err != nil {
		return p, err
	}
	p.SsoParam = &SsoParam{StartUrl: url, CliSsoRegion: ssoRegion}
	p.SsoAuth = &SsoAuth{ClientIdAndSecret: &ClientIdAndSecret{}, AccessTokenResult: &AccessTokenResult{}}
	p.setRegion(region)
	return p, nil
}

func getSsoParam(paramKey, paramMsg string, required bool) (string, error) {
	var value string
	var err error
	retryCount := 2
	for i := 0; i < retryCount; i++ {
		util.InfoWithOutLineWrap("? ")
		util.QuestionWithOutLineWrap(paramMsg)
		if value, err = util.ReadPlainTextInput(); err != nil {
			return value, util.UseTagError(err)
		}
		if !required || len(value) != 0 {
			return value, nil
		}
		err = util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
		if i < retryCount-1 {
			util.Errorln(err)
		}
	}
	return value, err
}

// SetConfigure 增加或修改配置信息
func (conf *Conf) SetConfigure(paramMap common.InputParams) {
	if _, customFlagValue := GetReservedParamValue(paramMap, CustomOldParam); customFlagValue.Value == util.TrueStr {
		if util.InteractiveMode {
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_COMMAND_CAN_NOT_EXECUTE_IN_INTERACTIVE_MODE_ERROR)))
			return
		}
		setCustomParam(conf, paramMap)
		return
	}

	if err := conf.setProfileContent(paramMap); err != nil {
		util.Errorln(err)
	}
}

// 分为新建profile和修改profile
func (conf *Conf) setProfileContent(paramMap common.InputParams) error {
	if conf.GetErr != nil {
		if NoConfigExistError(conf.GetErr.Error()) {
			if conf.Configuration, conf.GetErr = createConfigureByParam(paramMap); conf.GetErr != nil {
				return util.CliTagError(conf.GetErr)
			}
		} else {
			util.CLIDebug("Failed to obtain configuration file to modify.")
			return conf.GetErr
		}
	}
	_, profileName := GetReservedParamValue(paramMap, ProfileOldParam)
	confirmContinue, err := continueInCloudShell(conf, profileName.Value)
	if err != nil {
		return err
	}
	if !confirmContinue {
		util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CANCELED_SET_DEFAULT_PROFILE))
		return nil
	}
	if err = ModifyAndSaveConfiguration(conf.Configuration, profileName.Value, paramMap); err != nil {
		return err
	}
	if needSsoLogin(conf.Configuration, paramMap) {
		util.CliLogInfoAndInfoln(util.GetMessageWithTwoParam(util.MSG_CONFIG_SET_SSO_PARAM_SUCCESS, util.CliShortName, conf.Configuration.CurrentProfile))
	} else {
		util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
	}
	return nil
}

func needSsoLogin(c *configuration, paramMap common.InputParams) bool {
	if !AnyTargetParamExist(SsoAuthentication, paramMap) {
		return false
	}
	p, ok := c.GetProfile(c.CurrentProfile)
	if !ok {
		return false
	}
	return p.SsoAuth == nil || p.SsoParam == nil ||
		(p.SsoAuth.AccountId == util.NullString && p.SsoParam.AccountName == util.NullString) ||
		(p.SsoAuth.AgencyUrn == util.NullString && p.SsoParam.PermissionSetName == util.NullString) ||
		p.SsoAuth.AccessTokenResult == nil || p.SsoAuth.AccessTokenResult.ExpiresAt == util.NullString ||
		len(p.SsoAuth.AccessTokenResult.AccessToken) == 0
}

// DeleteConfigure 删除指定配置项或其custom参数
func (conf *Conf) DeleteConfigure(paramMap common.InputParams) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileOldParam)
	if profileKey == util.NullString {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, CliProfile)))
		return
	}
	// 若该profile不存在，直接返回，并且输出提示信息，该profile不存在
	if conf.Configuration.getProfileIndex(profileName.Value) == IndexInitValue {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		return
	}
	_, customFlag := GetReservedParamValue(paramMap, CustomOldParam)
	customParamKey, customParamValue := GetReservedParamValue(paramMap, CustomKeyOldParam)
	if customFlag.Value == util.TrueStr || customParamKey != util.NullString {
		deleteProfileCustomParam(conf.Configuration, profileName.Value, customParamValue.Value)
		return
	}
	// CloudShell场景下删除'default'配置项时进行确认
	if !util.IsMutual && profileName.Value == DefaultStr && util.CheckCloudShell() {
		util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_DELETE_DEFAULT_PROFILE_IN_CLOUDSHELL_TIPS))
		flag, err := util.ReadUserConfirm()
		if err != nil {
			util.Errorln(err)
			return
		}
		if !flag {
			util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
			return
		}
	}
	util.IsMutual = false
	deleteProfile(conf.Configuration, profileName.Value)
}

// ShowConfigure 查看配置项
func (conf *Conf) ShowConfigure(paramMap common.InputParams, write io.Writer) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileOldParam)
	if profileKey == util.NullString {
		if conf.Configuration.isEmpty() {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))
			return
		}
		profileName.Value = conf.Configuration.CurrentProfile
	}
	profile, ok := conf.Configuration.GetProfile(profileName.Value)
	if !ok {
		if profileKey == util.NullString {
			util.Errorln(util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, profileName.Value, util.CliShortName)))
		} else {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		}
		return
	}
	var err error
	var jsonStr string
	_, customFlagValue := GetReservedParamValue(paramMap, CustomOldParam)
	if customFlagValue.Value == util.TrueStr {
		if len(profile.CliCustom) == 0 {
			profile.CliCustom = make(map[string]*CustomValue)
		}
		if err = profile.purifyCustomValue(); err != nil {
			util.Errorln(util.CliTagError(err))
			return
		}
		jsonStr, err = util.ConvertMapToJsonStr(profile.CliCustom)
	} else {
		if conf.LegacyEncrypted {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_CONFIG_LEGACY_ENCRYPTED_SHOW_TIPS, util.CliShortName))
		}
		if err = profile.purifyAuthValue(); err != nil {
			util.Errorln(util.CliTagError(err))
			return
		}
		jsonStr, err = util.ConvertMapToJsonStr(profile)
	}
	if err != nil {
		util.CLIDebug("Failed to marshal profile. Cause: " + err.Error())
		util.Errorln(util.CliTagError(err))
		return
	}
	configCmdOutput(paramMap, write, jsonStr)
}

// ListConfigure 配置项列表查询
func (conf *Conf) ListConfigure(paramMap common.InputParams, write io.Writer) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	profiles := conf.Configuration.Profiles
	var err error
	var jsonStr string
	_, customFlagValue := GetReservedParamValue(paramMap, CustomOldParam)
	if customFlagValue.Value == util.TrueStr {
		customsConfig := CustomsConfig{CurrentProfile: conf.Configuration.CurrentProfile, CustomList: make([]CustomList, 0)}
		for i := range profiles {
			profiles[i].SetConfiguration(conf.Configuration)
			if len(profiles[i].CliCustom) == 0 {
				profiles[i].CliCustom = make(map[string]*CustomValue)
			}
			if err = profiles[i].purifyCustomValue(); err != nil {
				util.Errorln(util.CliTagError(err))
				return
			}
			customsConfig.CustomList = append(customsConfig.CustomList, CustomList{ProfileName: profiles[i].ProfileName,
				Customs: profiles[i].CliCustom})
		}
		jsonStr, err = util.ConvertMapToJsonStr(customsConfig)
	} else {
		for i := range profiles {
			profiles[i].SetConfiguration(conf.Configuration)
			if err = profiles[i].purifyAuthValue(); err != nil {
				util.Errorln(util.CliTagError(err))
				return
			}
		}
		jsonStr, err = util.ConvertMapToJsonStr(conf.Configuration)
	}
	if err != nil {
		util.CLIDebug("Failed to marshal the configuration: " + err.Error())
		util.Errorln(util.CliTagError(err))
		return
	}
	configCmdOutput(paramMap, write, jsonStr)
}

// CheckConfigureFormat 检查配置文件格式是否正确
func (conf *Conf) CheckConfigureFormat() {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
}

// GetLocalConfiguration 从根路径获取config文件内容
func (conf *Conf) GetLocalConfiguration() {
	if conf.Configuration == nil {
		conf.Configuration = &configuration{}
	}

	if !util.IsPathExist(common.ConfigPath) {
		conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
		return
	}

	mgr := NewConfigManager(common.ConfigPath)
	result, err := mgr.Load()
	if err != nil {
		conf.GetErr = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
			util.GetMessageWithOneParam(util.MSG_CONFIG_PARSE_ERROR, util.CliShortName)+util.OneSpaceStr+err.Error()))
		return
	}
	c := result.Config
	if c.IsLegacyEncrypted() {
		conf.LegacyEncrypted = true
		if !legacyEncryptedLoadWarned {
			// 初始化交互模式和交互模式的首次补全都会读取一次配置文件，如果不更新标记会导致警告被重打印两次。
			legacyEncryptedLoadWarned = true
			util.Warnln(util.GetMessageWithTwoParam(util.MSG_CONFIG_LEGACY_ENCRYPTED_LOAD_TIPS, util.CliShortName, util.CliShortName))
		}
	}
	saveFlag := c.assignDefaultValue()
	conf.Configuration = c

	if saveFlag && !c.IsLegacyEncrypted() {
		if conf.GetErr = saveConfiguration(c); conf.GetErr != nil {
			return
		}
		resetPromptNetwork()
	}
}

// CreateConfiguration 创建默认配置的 configuration 对象
func (conf *Conf) CreateConfiguration() {
	conf.Configuration = createDefaultConfiguration()
	conf.GetErr = nil
}
