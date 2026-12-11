// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

// TestSetLanguage 验证 setLanguage 设置语言字段
func TestSetLanguage(t *testing.T) {
	conf := configuration{}
	conf.setLanguage(util.LangEn)
	assert.Equal(t, util.LangEn, conf.Language)
}

// TestSetCurrentProfile 验证 setCurrentProfile 设置当前 profile 名
func TestSetCurrentProfile(t *testing.T) {
	conf := configuration{}
	conf.setCurrentProfile(DefaultStr)
	assert.Equal(t, DefaultStr, conf.CurrentProfile)
}

// TestSetAgreePrivacy_configure 验证 setAgreePrivacy 切换隐私同意状态
func TestSetAgreePrivacy_configure(t *testing.T) {
	conf := configuration{AgreePrivacy: util.TrueStr}
	conf.setAgreePrivacy(util.FalseStr)
	assert.Equal(t, util.FalseStr, conf.AgreePrivacy)
	conf.setAgreePrivacy(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.AgreePrivacy)
}

// TestSetWarning 验证 setWarning 切换告警模式
func TestSetWarning(t *testing.T) {
	conf := configuration{Warning: util.TrueStr}
	conf.setWarning(util.FalseStr)
	assert.Equal(t, util.FalseStr, conf.Warning)
	conf.setWarning(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.Warning)
}

// TestAutoSetMode 验证 autoSetMode 自动推断认证模式
func TestAutoSetMode(t *testing.T) {
	paramMap := common.InputParams{}
	autoSetMode(paramMap, common.Agency)
	assert.Len(t, paramMap, 1)
	assert.Equal(t, string(common.Agency), paramMap[CliMode].Value)

	autoSetMode(paramMap, common.AkSk)
	assert.Len(t, paramMap, 1)
	assert.Equal(t, string(common.Agency), paramMap[CliMode].Value)
}

// TestSetAuthParam 验证 setAuthParam 设置 agency 和 AKSK 认证参数
func TestSetAuthParam(t *testing.T) {
	testParams := common.InputParams{
		CliAgDomainId:    &common.InputParam{Value: "test", HasParsed: true},
		CliAgDomainName:  &common.InputParam{Value: "test", HasParsed: true},
		CliAgName:        &common.InputParam{Value: "test", HasParsed: true},
		CliSourceProfile: &common.InputParam{Value: "test", HasParsed: true},
		CliXAuthToken:    &common.InputParam{Value: "test", HasParsed: true},
	}
	testProfile := &Profile{}
	err := setAuthParam(testParams, testProfile)
	assert.Nil(t, err)

	testParams = common.InputParams{
		AccessKeyOldParam: &common.InputParam{Value: "test", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "test", HasParsed: true},
		ProfileOldParam:   &common.InputParam{Value: "test", HasParsed: true},
	}
	err = setAuthParam(testParams, testProfile)
	assert.Nil(t, err)
}

// TestSetSsoAuthParam_SsoAuth_Is_Null 验证 setSsoAuthParam 在 SsoAuth 为空时仅设置 SSO 登录参数
func TestSetSsoAuthParam_SsoAuth_Is_Null(t *testing.T) {
	testParam := common.InputParams{
		CliSsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		CliSsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth:  &SsoAuth{},
		SsoParam: &SsoParam{},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_sso_start_url", ssoProfile.SsoParam.StartUrl)
	assert.Equal(t, "test_sso_region", ssoProfile.SsoParam.CliSsoRegion)
	assert.Nil(t, ssoProfile.SsoAuth)
}

// TestSetSsoAuthParam_SsoAuth_Is_Not_Null_And_Param_Not_Same 验证 setSsoAuthParam 在登录参数变化时清除已有 SSO 认证数据
func TestSetSsoAuthParam_SsoAuth_Is_Not_Null_And_Param_Not_Same(t *testing.T) {
	testParam := common.InputParams{
		CliSsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		CliSsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test"},
			ClientIdAndSecret: &ClientIdAndSecret{
				ClientId:     "test",
				ClientSecret: "test",
				ExpiresAt:    strconv.Itoa(int(time.Now().Unix() + 600))},
			AccountId: "test", AgencyUrn: "test"},
		SsoParam: &SsoParam{StartUrl: "test_old_sso_start_url", CliSsoRegion: "test_old_sso_region"},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_sso_start_url", ssoProfile.SsoParam.StartUrl)
	assert.Equal(t, "test_sso_region", ssoProfile.SsoParam.CliSsoRegion)
	assert.Nil(t, ssoProfile.SsoAuth.AccessTokenResult)
	assert.NotNil(t, ssoProfile.SsoAuth.ClientIdAndSecret)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AccountId)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AgencyUrn)
}

// TestSetSsoAuthParam_SsoAuth_Is_Not_Null_And_Param_Same 验证 setSsoAuthParam 在登录参数不变时保留已有 SSO 认证数据
func TestSetSsoAuthParam_SsoAuth_Is_Not_Null_And_Param_Same(t *testing.T) {
	testParam := common.InputParams{
		CliSsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		CliSsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test"},
			ClientIdAndSecret: &ClientIdAndSecret{
				ClientId:     "testClientId",
				ClientSecret: "testClientSecret",
				ExpiresAt:    strconv.Itoa(int(time.Now().Unix() + 600))},
			AccountId: "testAccountId", AgencyUrn: "testAgencyUrn"},
		SsoParam: &SsoParam{StartUrl: "test_sso_start_url", CliSsoRegion: "test_sso_region"},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_sso_start_url", ssoProfile.SsoParam.StartUrl)
	assert.Equal(t, "test_sso_region", ssoProfile.SsoParam.CliSsoRegion)
	assert.NotNil(t, ssoProfile.SsoAuth.AccessTokenResult)
	assert.NotNil(t, ssoProfile.SsoAuth.ClientIdAndSecret)
	assert.Equal(t, "testAccountId", ssoProfile.SsoAuth.AccountId)
	assert.Equal(t, "testAgencyUrn", ssoProfile.SsoAuth.AgencyUrn)
}

// TestSetSsoAuthParam_Account_Name_Param_Not_Same 验证 setSsoAuthParam 在 account name 变化时清除 agency 信息
func TestSetSsoAuthParam_Account_Name_Param_Not_Same(t *testing.T) {
	testParam := common.InputParams{
		CliSsoAccountName: &common.InputParam{Value: "test_account_name", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test"},
			AccountId: "testAccountId", AgencyUrn: "testAgencyUrn"},
		SsoParam: &SsoParam{StartUrl: "test_sso_start_url", CliSsoRegion: "test_sso_region"},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_account_name", ssoProfile.SsoParam.AccountName)
	assert.NotNil(t, ssoProfile.SsoAuth.AccessTokenResult)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AccountId)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AgencyUrn)
}

// TestSetSsoAuthParam_Permission_Set_Name_Param_Not_Same 验证 setSsoAuthParam 在 permission set name 变化时清除 agency URN
func TestSetSsoAuthParam_Permission_Set_Name_Param_Not_Same(t *testing.T) {
	testParam := common.InputParams{
		CliSsoAccountName:       &common.InputParam{Value: "test_account_name", HasParsed: true},
		CliSsoPermissionSetName: &common.InputParam{Value: "test_permission_set_name", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test"},
			AccountId: "testAccountId", AgencyUrn: "testAgencyUrn"},
		SsoParam: &SsoParam{StartUrl: "test_sso_start_url", CliSsoRegion: "test_sso_region",
			AccountName: "test_account_name"},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_account_name", ssoProfile.SsoParam.AccountName)
	assert.NotNil(t, ssoProfile.SsoAuth.AccessTokenResult)
	assert.Equal(t, "testAccountId", ssoProfile.SsoAuth.AccountId)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AgencyUrn)
}

// TestIsSsoParamChange_No_Param_Change_And_Sso_Profile_Nil 验证 isSsoParamChange 在无参数变化且 profile 为空时全部返回 false
func TestIsSsoParamChange_No_Param_Change_And_Sso_Profile_Nil(t *testing.T) {
	ssoProfile := &Profile{}
	testParam := common.InputParams{}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
}

// TestIsSsoParamChange_Login_Param_Change_And_Sso_Profile_Nil 验证 isSsoParamChange 在 login 参数变化且 profile 为空时返回 loginParam=true
func TestIsSsoParamChange_Login_Param_Change_And_Sso_Profile_Nil(t *testing.T) {
	ssoProfile := &Profile{}
	testParam := common.InputParams{
		CliSsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		CliSsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.True(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
}

// TestIsSsoParamChange_All_Param_Change_And_Sso_Profile_Nil 验证 isSsoParamChange 在所有参数变化且 profile 为空时全部返回 true
func TestIsSsoParamChange_All_Param_Change_And_Sso_Profile_Nil(t *testing.T) {
	ssoProfile := &Profile{}
	testParam := common.InputParams{
		CliSsoStartUrl:          &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		CliSsoRegion:            &common.InputParam{Value: "test_sso_region", HasParsed: true},
		CliSsoAccountName:       &common.InputParam{Value: "test_sso_account_name", HasParsed: true},
		CliSsoPermissionSetName: &common.InputParam{Value: "test_sso_permission_set_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.True(t, loginParam)
	assert.True(t, accountName)
	assert.True(t, permissionSetName)
}

// TestIsSsoParamChange_Start_Url_Change_And_Has_Sso_Profile 验证 isSsoParamChange 在 startUrl 变化时返回 loginParam=true
func TestIsSsoParamChange_Start_Url_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{StartUrl: "test_old_sso_start_url"}}
	testParam := common.InputParams{
		CliSsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.True(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
}

// TestIsSsoParamChange_Sso_Regin_Change_And_Has_Sso_Profile 验证 isSsoParamChange 在 ssoRegion 变化时返回 loginParam=true
func TestIsSsoParamChange_Sso_Regin_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{CliSsoRegion: "test_old_sso_region"}}
	testParam := common.InputParams{
		CliSsoRegion: &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.True(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
}

// TestIsSsoParamChange_Account_Name_Param_Change_And_Has_Sso_Profile 验证 isSsoParamChange 在 account name 变化时返回 accountName=true
func TestIsSsoParamChange_Account_Name_Param_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{StartUrl: "test_sso_start_url", CliSsoRegion: "test_sso_region"}}
	testParam := common.InputParams{
		CliSsoStartUrl:    &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		CliSsoRegion:      &common.InputParam{Value: "test_sso_region", HasParsed: true},
		CliSsoAccountName: &common.InputParam{Value: "test_sso_account_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.True(t, accountName)
	assert.False(t, permissionSetName)
}

// TestIsSsoParamChange_Permission_Set_Name_Param_Change_And_Has_Sso_Profile 验证 isSsoParamChange 在 permission set name 变化时返回 permissionSetName=true
func TestIsSsoParamChange_Permission_Set_Name_Param_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{
		StartUrl: "test_sso_start_url", CliSsoRegion: "test_sso_region", AccountName: "test_sso_account_name"}}
	testParam := common.InputParams{
		CliSsoAccountName:       &common.InputParam{Value: "test_sso_account_name", HasParsed: true},
		CliSsoPermissionSetName: &common.InputParam{Value: "test_sso_permission_set_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.False(t, accountName)
	assert.True(t, permissionSetName)
}

// TestIsSsoParamChange_Only_Permission_Set_Name_Param_No_Change_And_Has_Sso_Profile 验证 isSsoParamChange 在 permission set name 未变化但 profile 中无值时返回 true
func TestIsSsoParamChange_Only_Permission_Set_Name_Param_No_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{PermissionSetName: "test_old_sso_permission_set_name"}}
	testParam := common.InputParams{
		CliSsoPermissionSetName: &common.InputParam{Value: "test_sso_permission_set_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.False(t, accountName)
	assert.True(t, permissionSetName)
}

// TestIsSsoParamChange_Permission_Set_Name_Param_No_Change_And_Has_Sso_Profile 验证 isSsoParamChange 在 permission set name 未变化且已有值时返回 false
func TestIsSsoParamChange_Permission_Set_Name_Param_No_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{
		PermissionSetName: "test_sso_permission_set_name", AccountName: "test_sso_account_name"}}
	testParam := common.InputParams{
		CliSsoPermissionSetName: &common.InputParam{Value: "test_sso_permission_set_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
}

// TestSetAgAuthParam 验证 setAgAuthParam 设置 agency 认证参数
func TestSetAgAuthParam(t *testing.T) {
	testParam := common.InputParams{
		CliAgDomainId:    &common.InputParam{Value: "test", HasParsed: true},
		CliAgDomainName:  &common.InputParam{Value: "test", HasParsed: true},
		CliAgName:        &common.InputParam{Value: "test", HasParsed: true},
		CliSourceProfile: &common.InputParam{Value: "test", HasParsed: true},
	}
	agProfile := &Profile{}
	setAgAuthParam(testParam, agProfile)
	for _, value := range []string{agProfile.AgencyDomainId, agProfile.AgencyDomainName, agProfile.AgencyName, agProfile.CliSourceProfile} {
		assert.Equal(t, "test", value)
	}
}

// TestSetAKSKAuthParam 验证 SetAKSKAuthParam 设置 AK/SK 和 SecurityToken 加密存储
func TestSetAKSKAuthParam(t *testing.T) {
	testParam := common.InputParams{
		CliAccessKey:     &common.InputParam{Value: "test", HasParsed: true},
		CliSecretKey:     &common.InputParam{Value: "test", HasParsed: true},
		CliSecurityToken: &common.InputParam{Value: "test", HasParsed: true},
	}
	akSkProfile := &Profile{}
	err := SetAKSKAuthParam(testParam, akSkProfile)
	assert.Nil(t, err)
	aK := akSkProfile.getAK()
	assert.Equal(t, "test", string(aK))
	delete(testParam, CliAccessKey)
	delete(testParam, CliSecretKey)
	testParam[CliSecurityToken] = &common.InputParam{Value: "test1", HasParsed: true}
	err = SetAKSKAuthParam(testParam, akSkProfile)
	assert.Nil(t, err)
	sT := akSkProfile.getSecToken()
	assert.Equal(t, "test", string(sT))
}

// TestModifyAndSaveConfiguration 验证 ModifyAndSaveConfiguration 修改配置并持久化，以及无效参数的错误返回
func TestModifyAndSaveConfiguration(t *testing.T) {
	conf := createTestConfiguration()
	conf.CurrentProfile = "test"
	inputParams := buildConfigParamMap()
	inputParams[LangOldParam] = &common.InputParam{Value: util.LangEn}
	err := ModifyAndSaveConfiguration(conf, util.NullString, inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(common.ConfigPath)

	inputParams[LangOldParam] = &common.InputParam{Value: util.LangCn}
	inputParams[ModeOldParam] = &common.InputParam{Value: "test"}
	err = ModifyAndSaveConfiguration(conf, DefaultStr, inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeOldParam, util.BracketJoined(GetShowModeList()))))

	inputParams[CliAgName] = &common.InputParam{Value: "test"}
	err = ModifyProfile(conf, DefaultStr, inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName)))
	delete(inputParams, LangOldParam)
	delete(inputParams, CliAgName)
	inputParams[ModeOldParam] = &common.InputParam{Value: string(common.AkSk), HasParsed: true}
}

// TestSetLangByInputParam 验证 setLangByInputParam 从输入参数设置语言并消费参数
func TestSetLangByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := common.InputParams{CliLang: &common.InputParam{Value: util.LangCn, HasParsed: true}}
	c.setLangByInputParam(paramMap)
	assert.Equal(t, util.LangCn, c.Language)
	assert.Len(t, paramMap, 0)
	c = &configuration{}
	c.setLangByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.Language)
}

// TestSetAgreeByInputParam 验证 setAgreeByInputParam 从输入参数设置隐私同意状态并消费参数
func TestSetAgreeByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := common.InputParams{CliAgreePrivacyStatement: &common.InputParam{Value: util.FalseStr}}
	c.setAgreeByInputParam(paramMap)
	assert.Equal(t, util.FalseStr, c.AgreePrivacy)
	assert.Len(t, paramMap, 0)

	c = &configuration{}
	c.setAgreeByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.AgreePrivacy)
}

// TestSetWarningByInputParam 验证 setWarningByInputParam 从输入参数设置告警模式并消费参数
func TestSetWarningByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := common.InputParams{CliWarning: &common.InputParam{Value: util.FalseStr}}
	c.setWarningByInputParam(paramMap)
	assert.Equal(t, util.FalseStr, c.Warning)
	assert.Len(t, paramMap, 0)

	c = &configuration{}
	c.setWarningByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.Warning)
}

// TestSetProfileValue 验证 setProfileValue 对各种参数（模式、AK/SK、超时、projectId、domainId、SSO）的校验和设置
func TestSetProfileValue(t *testing.T) {
	config := createTestConfiguration()
	profile := Profile{config: config, AccessKeyId: "ak"}
	err := setProfileValue(common.InputParams{ModeOldParam: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeOldParam,
		util.BracketJoined(GetShowModeList()))))

	err = setProfileValue(common.InputParams{AccessKeyOldParam: &common.InputParam{Value: "test"}, SecretKeyOldParam: &common.InputParam{Value: "test"}}, &profile)
	assert.Nil(t, err)

	err = setProfileValue(common.InputParams{RetryCountOldParam: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR,
		RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	err = setProfileValue(common.InputParams{CliSkipSecureVerify: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		CliSkipSecureVerify, util.BracketJoined(BoolValueList))))

	err = setProfileValue(common.InputParams{ReadTimeoutOldParam: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ReadTimeoutOldParam)))

	err = setProfileValue(common.InputParams{ConnectTimeoutOldParam: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ConnectTimeoutOldParam)))

	err = setProfileValue(common.InputParams{ProjectIdOldParam: &common.InputParam{Value: "forTestTooLongProjectIdOrDomainId"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR,
		ProjectIdOldParam, util.GetSupportUrl(util.AuthSupport))))

	err = setProfileValue(common.InputParams{DomainIdOldParam: &common.InputParam{Value: "forTestTooLongProjectIdOrDomainId"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_NOT_AKSK_DOMAINID_ERROR,
		DomainIdOldParam, string(profile.AuthMode))))

	err = setProfileValue(common.InputParams{DomainIdOldParam: &common.InputParam{Value: "forTestTooLongProjectIdOrDomainId"},
		ModeOldParam: &common.InputParam{Value: string(common.AkSk)}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR,
		DomainIdOldParam, util.GetSupportUrl(util.AuthSupport))))

	profile.AccessKeyId = ""
	err = setProfileValue(buildConfigParamMap(), &profile)
	assert.Nil(t, err)

	profile.AccessKeyId = ""
	err = setProfileValue(common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "test_start_url"},
		CliSsoRegion: &common.InputParam{Value: "test_sso_region"}}, &profile)
	assert.Nil(t, err)
}

// TestModifyAndSaveConfigurationApplyNewLanguage 验证配置保存成功后立即切换到目标语言
func TestModifyAndSaveConfigurationApplyNewLanguage(t *testing.T) {
	oldLang := util.MsgLang
	defer func() {
		util.SetMessageByLang(oldLang)
		util.SetLanguageVars(util.MsgLang)
	}()
	util.SetMessageByLang(util.LangCn)
	util.SetLanguageVars(util.MsgLang)
	defer util.RemovePath(common.ConfigPath)

	conf := configuration{Language: util.LangEn}
	err := ModifyAndSaveConfiguration(&conf, util.NullString, common.InputParams{})
	assert.Nil(t, err)
	assert.Equal(t, util.LangEn, util.MsgLang)
	assert.Equal(t, "Configuration successful.", util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
}
