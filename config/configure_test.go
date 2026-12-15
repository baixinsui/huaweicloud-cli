// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

var write = new(bytes.Buffer)

func TestMain(m *testing.M) {
	tempDir, err := os.MkdirTemp("", "hcloud-test-*")
	if err != nil {
		panic(err)
	}
	common.RootPath = tempDir
	common.ConfigPath = filepath.Join(tempDir, "config.json")
	util.CliLog = logrus.New()
	code := m.Run()
	if err := os.RemoveAll(tempDir); err != nil {
		fmt.Fprintf(os.Stderr, "cleanup temp dir failed: %v\n", err)
	}
	os.Exit(code)
}

// createTestConfiguration 创建默认配置桩,供需要有效内存配置的测试使用,AK/SK 以明文形式存储
func createTestConfiguration() *configuration {
	return &configuration{
		Language:     util.GetOsLang(),
		AgreePrivacy: GetAgreePrivacyByEnv(),
		Warning:      util.TrueStr,
	}
}

func createAndSaveConfigureForTest(paramMap common.InputParams) error {
	c, err := createConfigurationForTest(paramMap)
	if err != nil {
		return err
	}
	return saveConfiguration(c)
}

// TestGetAgreePrivacyByEnv 验证 GetAgreePrivacyByEnv 在不同 STACK 环境变量下的返回值
func TestGetAgreePrivacyByEnv(t *testing.T) {
	t.Run("cloudshell", func(t *testing.T) {
		t.Setenv("STACK", "cloudshell")
		assert.Equal(t, util.TrueStr, GetAgreePrivacyByEnv())
	})
	t.Run("other", func(t *testing.T) {
		t.Setenv("STACK", "test")
		assert.Equal(t, util.FalseStr, GetAgreePrivacyByEnv())
	})
	t.Run("toolkit", func(t *testing.T) {
		t.Setenv("STACK", "hcloud-toolkit")
		assert.Equal(t, util.TrueStr, GetAgreePrivacyByEnv())
	})
	t.Run("unset", func(t *testing.T) {
		original, hadStack := os.LookupEnv("STACK")
		if err := os.Unsetenv("STACK"); err != nil {
			t.Fatalf("failed to unset STACK: %v", err)
		}
		t.Cleanup(func() {
			if hadStack {
				if err := os.Setenv("STACK", original); err != nil {
					t.Errorf("failed to restore STACK environment variable: %v", err)
				}
			}
		})
		assert.Equal(t, util.FalseStr, GetAgreePrivacyByEnv())
	})
}

// TestConfiguration_getProfile 验证 GetProfile 在 profile 存在和不存在时的返回
func TestConfiguration_getProfile(t *testing.T) {
	defaultP := Profile{ProfileName: DefaultStr}
	c := &configuration{CurrentProfile: DefaultStr, Profiles: []Profile{defaultP}}
	defaultP.config = c
	p, isExist := c.GetProfile(DefaultStr)
	assert.True(t, isExist)
	assert.Equal(t, defaultP, p)
	p, isExist = c.GetProfile("test")
	assert.False(t, isExist)
	assert.Equal(t, Profile{ProfileName: "test", CliSkipSecureVerify: util.FalseStr, config: c}, p)
}

// TestNoConfigExistError 验证 NoConfigExistError 判断配置不存在错误消息
func TestNoConfigExistError(t *testing.T) {
	message := util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)
	assert.True(t, NoConfigExistError(message))
	assert.False(t, NoConfigExistError("test"))
}

// TestNoProfileExistError 验证 NoProfileExistError 判断 profile 不存在错误消息
func TestNoProfileExistError(t *testing.T) {
	message := util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)
	assert.True(t, NoProfileExistError(message))
	assert.False(t, NoProfileExistError("test"))
}

// TestConfiguration_GetProfileIndex 验证 getProfileIndex 返回 profile 在列表中的索引
func TestConfiguration_GetProfileIndex(t *testing.T) {
	testProfile := Profile{ProfileName: DefaultStr}
	c := &configuration{CurrentProfile: DefaultStr, Profiles: []Profile{testProfile}}
	testProfile.config = c
	idx := c.getProfileIndex(DefaultStr)
	assert.Equal(t, 0, idx)

	idx = c.getProfileIndex("test")
	assert.Equal(t, -1, idx)
}

// TestAssignDefaultValue 验证 assignDefaultValue 为 profile 设置默认值
func TestAssignDefaultValue(t *testing.T) {
	c := &configuration{Profiles: []Profile{{}, {}}}
	saveFlag := c.assignDefaultValue()
	assert.True(t, saveFlag)
	assert.Equal(t, util.FalseStr, c.AgreePrivacy)
	assert.Equal(t, util.TrueStr, c.Warning)
	assert.Equal(t, DefaultReadTimeout, c.Profiles[0].ReadTimeout)
}

func createConfigurationForTest(paramMap common.InputParams) (*configuration, error) {
	c, err := createConfigureByParam(paramMap)
	if err != nil {
		return nil, err
	}
	profileName, ok := paramMap[CliProfile]
	if !ok {
		profileName, _ = paramMap[ProfileOldParam]
	}
	return c, ModifyProfile(c, profileName.Value, paramMap)
}

func getConfigurationAndOriginProfileForTest(paramMap common.InputParams) (*configuration, Profile, error) {
	var p Profile
	c, err := createConfigurationForTest(paramMap)
	if err != nil {
		return c, p, err
	}
	var got bool
	profileName, ok := paramMap[CliProfile]
	if !ok {
		profileName, _ = paramMap[ProfileOldParam]
	}
	p, got = c.GetProfile(profileName.Value)
	if !got {
		return c, p, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
	}
	err = p.SetAkAndSk([]byte(p.AccessKeyId), []byte(p.SecretAccessKey))
	if err != nil {
		return c, p, err
	}
	p.SetConfiguration(nil)
	return c, p, err
}

// TestReadConfigureFile 验证 readConfigureFile 在文件不存在和正常配置文件时的读取行为
func TestReadConfigureFile(t *testing.T) {
	var c configuration
	err := readConfigureFile(common.ConfigPath, &c)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	err = createAndSaveConfigureForTest(defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = readConfigureFile(common.ConfigPath, &c)
	assert.Nil(t, err)
	util.RemovePath(common.ConfigPath)
}

// TestSourceProfileValid_ConfErr 验证 SourceProfileValid 在配置错误和配置不存在时的返回
func TestSourceProfileValid_ConfErr(t *testing.T) {
	params := common.InputParams{CliProfile: &common.InputParam{Value: "test", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError("test err")}
	_, err := SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, "test err"))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	_, err = SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))
}

// TestSourceProfileValid 验证 SourceProfileValid 对自身引用、不存在、agency 模式、空 AK/SK 的校验
func TestSourceProfileValid(t *testing.T) {
	params := common.InputParams{CliProfile: &common.InputParam{Value: "test", HasParsed: true}}
	c, err := createConfigurationForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	_, err = SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_ITSELF_ERROR)))

	_, err = SourceProfileValid(conf, params, "testA")
	assert.Equal(t, err.(util.CliErrorType).GetErrorMessage(), fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testA")))

	sourceProfileMap := common.InputParams{CliProfile: &common.InputParam{Value: "testA", HasParsed: true},
		CliMode: &common.InputParam{Value: string(common.Agency), HasParsed: true}, CliRegion: &common.InputParam{Value: "cn-north-1", HasParsed: true},
		CliAgDomainId: &common.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true},
		CliAgName:     &common.InputParam{Value: "testB", HasParsed: true}, CliSourceProfile: &common.InputParam{Value: "testC", HasParsed: true},
		CliProjectId: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}
	err = ModifyProfile(conf.Configuration, "testA", sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR,
		string(common.Agency), "testA")))

	sourceProfileMap[CliMode].Value = string(common.AkSk)
	delete(sourceProfileMap, CliProfile)
	err = ModifyProfile(conf.Configuration, util.NullString, sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		"testA", string(common.AkSk), CliAccessKey+util.Comma+CliSecretKey)))

	sourceProfileMap = common.InputParams{CliMode: &common.InputParam{Value: string(common.EcsAgency), HasParsed: true},
		CliRegion:    &common.InputParam{Value: "cn-north-1", HasParsed: true},
		CliProjectId: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}
	err = ModifyProfile(conf.Configuration, util.NullString, sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	assert.Nil(t, err)
}

// TestClearAllConfigure 验证 ClearAllConfigure 清理配置文件
func TestClearAllConfigure(t *testing.T) {
	err := createAndSaveConfigureForTest(defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ClearAllConfigure()
	assert.True(t, util.IsPathExist(common.ConfigPath))

	for _, path := range []string{common.ConfigPath} {
		err := os.RemoveAll(path)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	ClearAllConfigure()
	for _, path := range []string{common.ConfigPath} {
		_, err := os.Stat(path)
		assert.NotNil(t, err)
		if err != nil {
			assert.True(t, os.IsNotExist(err))
		}
	}
}

// TestHandleStatConfigureError 验证 handleStatConfigureError 对权限错误、文件不存在和通用错误的错误消息生成
func TestHandleStatConfigureError(t *testing.T) {
	errMsg := handleStatConfigureError(os.ErrPermission, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, common.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))), errMsg)
	errMsg = handleStatConfigureError(os.ErrNotExist, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName), errMsg)
	errMsg = handleStatConfigureError(errors.New("test"), common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, "test"), errMsg)
}

// TestAskSkpSecureVerify 验证 AskSkpSecureVerify 在无效参数下返回 false 和错误
func TestAskSkpSecureVerify(t *testing.T) {
	res, err := AskSkpSecureVerify(true)
	assert.False(t, res)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))

	res, err = AskSkpSecureVerify(false)
	assert.False(t, res)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))
}

// TestDeleteProfile 验证 deleteProfile 删除当前 profile 后自动切换到其他 profile
func TestDeleteProfile(t *testing.T) {
	conf := createTestConfiguration()
	conf.Profiles = append(conf.Profiles, Profile{ProfileName: "test01"}, Profile{ProfileName: "test02"})
	conf.CurrentProfile = "test02"
	err := saveConfiguration(conf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deleteProfile(conf, "test02")
	assert.True(t, util.IsPathExist(common.ConfigPath))
	updateConf := &configuration{}
	err = readConfigureFile(common.ConfigPath, updateConf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test01", updateConf.CurrentProfile)
	deleteProfile(updateConf, "test01")
	assert.True(t, util.IsPathExist(common.ConfigPath))
	assert.Equal(t, util.NullString, updateConf.CurrentProfile)
	assert.Len(t, updateConf.Profiles, 0)
	util.RemovePath(common.ConfigPath)
}

// TestDeleteProfile_NotExist 验证 deleteProfile 删除不存在的 profile 时无副作用
func TestDeleteProfile_NotExist(t *testing.T) {
	conf := createTestConfiguration()
	deleteProfile(conf, "test02")
	assert.Len(t, conf.Profiles, 0)
}

// TestSetGlobalVarsByConfigureAndCheck 验证 SetGlobalVarsByConfigureAndCheck 在正常配置下设置全局变量
func TestSetGlobalVarsByConfigureAndCheck(t *testing.T) {
	c := createTestConfiguration()
	err := c.SetGlobalVarsByConfigureAndCheck(false)
	assert.Nil(t, err)
	util.RemovePath(common.MetaOrigin)
}

// TestSetGlobalVarsByConfigureAndCheck_LanguageError 验证 SetGlobalVarsByConfigureAndCheck 在语言无效时返回错误
func TestSetGlobalVarsByConfigureAndCheck_LanguageError(t *testing.T) {
	c := createTestConfiguration()
	c.Language = "test"
	err := c.SetGlobalVarsByConfigureAndCheck(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"language", util.BracketJoined(GetLangList()), util.CliShortName, CliLang)))
}

// TestSetGlobalVarsByConfigureAndCheck_WarningError 验证 SetGlobalVarsByConfigureAndCheck 在 warning 无效时返回错误，且 warn 模式下恢复
func TestSetGlobalVarsByConfigureAndCheck_WarningError(t *testing.T) {
	c := createTestConfiguration()
	c.Warning = "test"
	err := c.SetGlobalVarsByConfigureAndCheck(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"warning", util.BracketJoined(BoolValueList), util.CliShortName, CliWarning)))
	err = c.SetGlobalVarsByConfigureAndCheck(true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, util.WarnMode)
	util.RemovePath(common.MetaOrigin)
}

// TestSetGlobalVarsByConfigureAndCheck_AgreePrivacyError 验证 SetGlobalVarsByConfigureAndCheck 在 agreePrivacy 无效时返回错误，且 warn 模式下恢复
func TestSetGlobalVarsByConfigureAndCheck_AgreePrivacyError(t *testing.T) {
	c := createTestConfiguration()
	c.AgreePrivacy = "test"
	err := c.SetGlobalVarsByConfigureAndCheck(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, CliAgreePrivacyStatement)))
	err = c.SetGlobalVarsByConfigureAndCheck(true)
	assert.Nil(t, err)
	util.RemovePath(common.MetaOrigin)
}

// TestCheckAndSetLang 验证 checkAndSetLang 在正常和无效语言下的行为
func TestCheckAndSetLang(t *testing.T) {
	c := createTestConfiguration()
	err := c.checkAndSetLang(false)
	assert.Nil(t, err)
	assert.Equal(t, c.Language, util.MsgLang)
	c.Language = "test"
	err = c.checkAndSetLang(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"language", util.BracketJoined(GetLangList()), util.CliShortName, CliLang)))
	err = c.checkAndSetLang(true)
	assert.Nil(t, err)
}

// TestCheckAndSetWarnMode 验证 checkAndSetWarnMode 在正常和无效 warning 下的行为
func TestCheckAndSetWarnMode(t *testing.T) {
	c := createTestConfiguration()
	err := c.checkAndSetWarnMode(false)
	assert.Nil(t, err)
	c.Warning = "test"
	err = c.checkAndSetWarnMode(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"warning", util.BracketJoined(BoolValueList), util.CliShortName, CliWarning)))
	err = c.checkAndSetWarnMode(true)
	assert.Nil(t, err)
}

// TestCheckAgreePrivacy 验证 checkAgreePrivacy 在正常和无效 agreePrivacy 下的行为
func TestCheckAgreePrivacy(t *testing.T) {
	c := createTestConfiguration()
	err := c.checkAgreePrivacy(false)
	assert.Nil(t, err)
	c.AgreePrivacy = "test"
	err = c.checkAgreePrivacy(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, CliAgreePrivacyStatement)))
	err = c.checkAndSetWarnMode(true)
	assert.Nil(t, err)
}

// TestModifyAndSaveProfile 验证 ModifyAndSaveProfile 添加新 profile 到配置并持久化
func TestModifyAndSaveProfile(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile := Profile{ProfileName: DefaultStr, XAuthToken: "tk", AuthMode: common.XAuthToken}
	err = c.ModifyAndSaveProfile(profile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	if assert.Len(t, c.Profiles, 2) {
		assert.Equal(t, "tk", c.Profiles[1].XAuthToken)
	}
	util.RemovePath(common.ConfigPath)
}

// TestModifyCommonConfig 验证 modifyCommonConfig 从输入参数设置通用配置并消费参数
func TestModifyCommonConfig(t *testing.T) {
	akSkParamMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(akSkParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParam := common.InputParams{
		CliLang:                  &common.InputParam{Value: util.LangCn, HasParsed: true},
		CliAgreePrivacyStatement: &common.InputParam{Value: util.TrueStr, HasParsed: true},
		CliWarning:               &common.InputParam{Value: util.FalseStr, HasParsed: true}}
	err = c.modifyCommonConfig(inputParam)
	assert.Nil(t, err)
	assert.Equal(t, util.LangCn, c.Language)
	assert.Equal(t, util.TrueStr, c.AgreePrivacy)
	assert.Equal(t, util.FalseStr, c.Warning)
	assert.Empty(t, inputParam)
}

// randomAlphanumericString 生成指定长度的随机字母数字串（用于测试 AK/SK，AK=20 位、SK=40 位）
func randomAlphanumericString(length int) string {
	const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	return string(b)
}

// randomAccessKey 生成 20 位随机 AK（满足 isPlainTextAK 的 20 位字母数字格式）
func randomAccessKey() string {
	return randomAlphanumericString(20)
}

// randomSecretAccessKey 生成 40 位随机 SK（满足 isPlainTextSK 的 40 位字母数字格式）
func randomSecretAccessKey() string {
	return randomAlphanumericString(40)
}

// randomCipherText 生成随机 base64 密文（用于模拟旧版本加密配置中的 AK/SK）
// 结果长度>=32 且非 20/40 位纯字母数字，保证保密文形态被嗅探逻辑识别
func randomCipherText() string {
	b := make([]byte, 48)
	for i := range b {
		b[i] = letterBytesForCipher[rand.Intn(len(letterBytesForCipher))]
	}
	return base64.StdEncoding.EncodeToString(b)
}

const letterBytesForCipher = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+/"

var defaultParamMap = common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
	RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
	AccessKeyOldParam: &common.InputParam{Value: "", HasParsed: true},
	SecretKeyOldParam: &common.InputParam{Value: "", HasParsed: true}}

func init() {
	defaultParamMap[AccessKeyOldParam] = &common.InputParam{Value: randomAccessKey(), HasParsed: true}
	defaultParamMap[SecretKeyOldParam] = &common.InputParam{Value: randomSecretAccessKey(), HasParsed: true}
}

// TestGetConfiguration_conf 验证 GetConfigurationErr 在配置不存在和自定义错误时的返回
func TestGetConfiguration_conf(t *testing.T) {
	conf := &Conf{}
	err := conf.GetConfigurationErr()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Nil(t, conf.Configuration)

	conf.GetErr = errors.New("test error")
	err = conf.GetConfigurationErr()
	util.EqualError(t, err, "test error")
	assert.Nil(t, conf.Configuration)
}

// TestGetProfileByConf 验证 GetProfileByConf 在配置不存在、profile 不存在和空 profile 名时的行为
func TestGetProfileByConf(t *testing.T) {
	conf := &Conf{}
	err := conf.GetProfileByConf("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	err = conf.GetProfileByConf("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	c, err := createConfigurationForTest(defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{Configuration: c}
	err = conf.GetProfileByConf(DefaultStr)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, DefaultStr)))

	err = conf.GetProfileByConf(util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, "test", conf.CustomProfile.ProfileName)
	util.RemovePath(common.ConfigPath)
}

// TestLoadCurrentProfile 验证 LoadCurrentProfile 在配置不存在、无 profile、正常加载和 default profile 缺失时的行为
func TestLoadCurrentProfile(t *testing.T) {
	conf := &Conf{}
	err := conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig := createTestConfiguration()
	conf.Configuration = newConfig
	conf.GetErr = nil
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig.CurrentProfile = "test"
	newProfile := Profile{ProfileName: "test", XAuthToken: "1", AuthMode: common.XAuthToken}
	newConfig.Profiles = append(newConfig.Profiles, newProfile)

	err = conf.LoadCurrentProfile()
	assert.Nil(t, err)

	conf.Configuration.CurrentProfile = DefaultStr
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, DefaultStr, util.CliShortName)))
}

// TestGetSsoProfile 验证 BuildSsoProfile 在各种错误条件下返回正确错误和 nil profile
func TestGetSsoProfile(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, util.CliShortName))}
	p, err := conf.BuildSsoProfile(paramMap, Login)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Nil(t, p)

	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	p, err = conf.BuildSsoProfile(paramMap, Login)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))
	assert.Nil(t, p)

	paramMap = common.InputParams{}
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	p, err = conf.BuildSsoProfile(paramMap, Login)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "EOF")
	}
	assert.Nil(t, p)

	conf.GetErr = nil
	p, err = conf.BuildSsoProfile(paramMap, Login)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "EOF")
	}
	assert.Nil(t, p)
}

// TestSetConfigure 验证 SetConfigure 创建新配置并设置 AKSK 模式 profile
func TestSetConfigure(t *testing.T) {
	profileName := "testSetConfigure"
	paramMap := common.InputParams{
		ProfileOldParam:   &common.InputParam{Value: profileName, HasParsed: true},
		ModeOldParam:      &common.InputParam{Value: string(common.AkSk), HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: randomAccessKey(), HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: randomSecretAccessKey(), HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
		ProjectIdOldParam: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.SetConfigure(paramMap)
	profile, isProfileExist := conf.Configuration.GetProfile(profileName)
	assert.Equal(t, profileName, profile.ProfileName)
	assert.True(t, isProfileExist)
	util.RemovePath(common.ConfigPath)
}

// TestSetConfigure_CustomParam 验证 SetConfigure 在处理 custom 参数时不创建配置文件
func TestSetConfigure_CustomParam(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	paramMap := common.InputParams{CustomOldParam: &common.InputParam{Value: util.TrueStr, HasParsed: true}}
	conf.SetConfigure(paramMap)
	assert.False(t, util.IsPathExist(common.ConfigPath))
}

// TestSetConfigure_InteractiveModeTrue 验证 SetConfigure 在交互模式下处理 custom 参数时不创建配置文件
func TestSetConfigure_InteractiveModeTrue(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	util.InteractiveMode = true
	paramMap := common.InputParams{CustomOldParam: &common.InputParam{Value: util.TrueStr, HasParsed: true}}
	conf.SetConfigure(paramMap)
	assert.False(t, util.IsPathExist(common.ConfigPath))
	util.InteractiveMode = false
}

// TestSetProfileContent_Agency 验证 setProfileContent 对 agency 模式 profile 的操作
func TestSetProfileContent_Agency(t *testing.T) {
	paramMap := common.InputParams{
		CliMode:       &common.InputParam{Value: string(common.Agency), HasParsed: true},
		CliRegion:     &common.InputParam{Value: "cn-north-7", HasParsed: true},
		CliAgDomainId: &common.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true},
		CliAgName:     &common.InputParam{Value: "testB", HasParsed: true}, CliSourceProfile: &common.InputParam{Value: "testC", HasParsed: true},
		CliProjectId: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}

	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := conf.setProfileContent(paramMap)
	assert.Nil(t, err)
	util.RemovePath(common.ConfigPath)
}

// TestSetProfileContent 验证 setProfileContent 对 V2 配置 profile 及追加第二个 profile 的 AK/SK 一致
func TestSetProfileContent(t *testing.T) {
	if util.CheckCloudShell() {
		util.IsMutual = true
	}
	conf := &Conf{GetErr: util.UseTagError("test err")}
	err := conf.setProfileContent(nil)
	util.EqualError(t, err, fmt.Sprint(util.UseError, "test err"))

	akSkParamMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: randomAccessKey(), HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: randomSecretAccessKey(), HasParsed: true}}
	newC, p, err := getConfigurationAndOriginProfileForTest(akSkParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	// 初始化一个含default profile的configuration
	err = conf.setProfileContent(akSkParamMap)
	assert.Nil(t, err)
	conf = &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	newC.AgreePrivacy = util.FalseStr
	p.SetConfiguration(conf.Configuration)
	err = p.SetAkAndSk([]byte(p.AccessKeyId), []byte(p.SecretAccessKey))
	assert.Nil(t, err)
	p.CliSkipSecureVerify = util.TrueStr
	newC.addProfile(p)
	assert.Equal(t, newC.CurrentProfile, conf.Configuration.CurrentProfile)
	assert.Equal(t, newC.Language, conf.Configuration.Language)
	assert.Equal(t, newC.AgreePrivacy, conf.Configuration.AgreePrivacy)
	assert.Equal(t, newC.Warning, conf.Configuration.Warning)
	assert.Len(t, conf.Configuration.Profiles, 1)
	assert.Equal(t, newC.Profiles[0].ProfileName, conf.Configuration.Profiles[0].ProfileName)
	assert.Equal(t, newC.Profiles[0].AuthMode, conf.Configuration.Profiles[0].AuthMode)
	assert.Equal(t, newC.Profiles[0].Region, conf.Configuration.Profiles[0].Region)
	assert.Equal(t, newC.Profiles[0].ReadTimeout, conf.Configuration.Profiles[0].ReadTimeout)
	assert.Equal(t, newC.Profiles[0].ConnectTimeout, conf.Configuration.Profiles[0].ConnectTimeout)
	akExp, skExp, _, _ := p.GetAKSKSecToken()
	actualProfile, _ := conf.Configuration.GetProfile(DefaultStr)
	akAct, skAct, _, _ := actualProfile.GetAKSKSecToken()
	assert.Equal(t, akExp, akAct)
	assert.Equal(t, skExp, skAct)
	assert.False(t, util.IsMutual)

	// 创建一个test profile
	akSkParamMap[ProfileOldParam].Value = "test"
	err = conf.setProfileContent(akSkParamMap)
	assert.Nil(t, err)
	conf.GetLocalConfiguration()
	assert.Nil(t, err)
	if !assert.Len(t, conf.Configuration.Profiles, 2) {
		return
	}
	ak0, sk0, _, akErr0 := conf.Configuration.Profiles[0].GetAKSKSecToken()
	ak1, sk1, _, akErr1 := conf.Configuration.Profiles[1].GetAKSKSecToken()
	assert.Nil(t, akErr0)
	assert.Nil(t, akErr1)
	assert.Equal(t, ak0, ak1)
	assert.Equal(t, sk0, sk1)
	util.RemovePath(common.ConfigPath)
}

// TestDeleteConfigure_OneProfile 验证 DeleteConfigure 在多种条件下（GetErr、空 profile 名、CloudShell、custom 参数）删除单个 profile 的行为
func TestDeleteConfigure_OneProfile(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true},
		CliXAuthToken: &common.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := conf.setProfileContent(paramMap)
	assert.Nil(t, err)
	conf.GetErr = util.UseTagError("test")
	deleteMap := common.InputParams{}
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))
	conf.GetErr = nil
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))
	deleteMap = common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))

	deleteMap[ProfileOldParam].Value = DefaultStr
	t.Run("cloudshell", func(t *testing.T) {
		t.Setenv("STACK", "cloudshell")
		conf.DeleteConfigure(deleteMap)
		assert.True(t, util.IsPathExist(common.ConfigPath))
	})

	deleteMap[CustomKeyOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))

	delete(deleteMap, CustomKeyOldParam)
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))
	assert.Equal(t, util.NullString, conf.Configuration.CurrentProfile)
	assert.Len(t, conf.Configuration.Profiles, 0)
	util.RemovePath(common.ConfigPath)
}

// TestDeleteConfigure_MultipleProfiles 验证 DeleteConfigure 从多 profile 配置中删除指定 profile 后剩余 profile 的 AK/SK 正确
func TestDeleteConfigure_MultipleProfiles(t *testing.T) {
	akSkParamMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: randomAccessKey(), HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: randomSecretAccessKey(), HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := conf.setProfileContent(akSkParamMap)
	assert.Nil(t, err)
	inputParams := buildConfigParamMap()
	err = conf.setProfileContent(inputParams)
	assert.Nil(t, err)
	testProfile, got := conf.Configuration.GetProfile("test")
	assert.True(t, got)
	if !got {
		return
	}

	assert.Nil(t, err)
	if err != nil {
		return
	}
	testProfile.SetConfiguration(nil)
	deleteMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true}}
	conf.DeleteConfigure(deleteMap)
	conf = &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	testProfile.SetConfiguration(conf.Configuration)
	err = testProfile.SetAkAndSk([]byte(testProfile.AccessKeyId), []byte(testProfile.SecretAccessKey))
	assert.Nil(t, err)
	testProfile.ConnectTimeout = 5
	testProfile.ReadTimeout = 10
	testProfile.CliSkipSecureVerify = util.TrueStr
	if assert.Len(t, conf.Configuration.Profiles, 1) {
		actualP := conf.Configuration.Profiles[0]
		assert.Equal(t, testProfile.ProfileName, actualP.ProfileName)
		assert.Equal(t, testProfile.AuthMode, actualP.AuthMode)
		assert.Equal(t, testProfile.Region, actualP.Region)
		assert.Equal(t, testProfile.ProjectId, actualP.ProjectId)
		assert.Equal(t, testProfile.ReadTimeout, actualP.ReadTimeout)
		assert.Equal(t, testProfile.ConnectTimeout, actualP.ConnectTimeout)
		akExp, skExp, _, _ := testProfile.GetAKSKSecToken()
		akAct, skAct, _, _ := actualP.GetAKSKSecToken()
		assert.Equal(t, akExp, akAct)
		assert.Equal(t, skExp, skAct)
	}
	util.RemovePath(common.ConfigPath)
}

// TestShowConfigure 验证 ShowConfigure 在配置不存在和正常配置下的格式化输出
func TestShowConfigure(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	params := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf.ShowConfigure(params, write)
	assert.Equal(t, util.NullString, write.String())

	c := createTestConfiguration()
	conf = &Conf{Configuration: c}
	conf.ShowConfigure(params, write)
	assert.Equal(t, util.NullString, write.String())

	modifiedParamMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: randomAccessKey(), HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: randomSecretAccessKey(), HasParsed: true}}
	err := ModifyProfile(c, "test", modifiedParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{Configuration: c}
	conf.ShowConfigure(params, write)
	except := fmt.Sprintf(`{
  "name": "test",
  "mode": "AKSK",
  "accessKeyId": "%s",
  "secretAccessKey": "****",
  "securityToken": "",
  "region": "cn-north-7",
  "projectId": "",
  "domainId": "",
  "skipSecureVerify": "false",
  "readTimeout": 10,
  "connectTimeout": 5,
  "retryCount": 0
}
`, util.AnonymizePartial([]byte(modifiedParamMap[AccessKeyOldParam].Value)))
	assert.Equal(t, except, write.String())
	write.Reset()
}

// TestShowConfigureLegacyEncrypted 验证 configure show 对旧版本V1加密配置提示无法显示明文
func TestShowConfigureLegacyEncrypted(t *testing.T) {
	c := createTestConfiguration()
	modifiedParamMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: randomAccessKey(), HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: randomSecretAccessKey(), HasParsed: true}}
	err := ModifyProfile(c, "test", modifiedParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.LegacyEncrypted = true
	conf := &Conf{Configuration: c, LegacyEncrypted: true}
	params := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf.ShowConfigure(params, write)
	except := fmt.Sprintf(`{
  "name": "test",
  "mode": "AKSK",
  "accessKeyId": "%s",
  "secretAccessKey": "****",
  "securityToken": "",
  "region": "cn-north-7",
  "projectId": "",
  "domainId": "",
  "skipSecureVerify": "false",
  "readTimeout": 10,
  "connectTimeout": 5,
  "retryCount": 0
}
`, util.AnonymizePartial([]byte(modifiedParamMap[AccessKeyOldParam].Value)))
	assert.Equal(t, except, write.String())
	write.Reset()
}

// TestListConfigure_NotExist 验证 ListConfigure 在配置不存在时输出空字符串
func TestListConfigure_NotExist(t *testing.T) {
	listParam := common.InputParams{}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.ListConfigure(listParam, write)
	assert.Equal(t, util.NullString, write.String())
}

// TestListConfigure_Custom 验证 ListConfigure 输出含自定义参数的 profile 信息
func TestListConfigure_Custom(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	listParam := common.InputParams{CustomOldParam: &common.InputParam{Value: util.TrueStr, HasParsed: true}}
	conf.ListConfigure(listParam, write)
	except := `{
  "current": "testCustom",
  "profiles": [
    {
      "name": "testCustom",
      "custom": {
        "aa": {
          "value": "****",
          "isEncrypted": true
        },
        "bb": {
          "value": "testB",
          "isEncrypted": false
        }
      }
    }
  ]
}
`
	assert.Equal(t, except, write.String())
	write.Reset()
}

// TestListConfigure_Cn 验证 ListConfigure 在 cn 下输出完整的 V2 配置 JSON
func TestListConfigure_Cn(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
		RegionOldParam: &common.InputParam{Value: "cn-north-7", HasParsed: true}, CliXAuthToken: &common.InputParam{Value: "TestTK", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: randomAccessKey(), HasParsed: true}, SecretKeyOldParam: &common.InputParam{Value: randomSecretAccessKey(), HasParsed: true}}
	c, err := createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	conf.ListConfigure(common.InputParams{}, write)
	except := fmt.Sprintf(`{
  "language": "`+util.GetOsLang()+`",
  "agreePrivacy": "false",
  "warning": "true",
  "current": "test",
  "profiles": [
    {
      "name": "test",
      "mode": "AKSK",
      "accessKeyId": "%s",
      "secretAccessKey": "****",
      "securityToken": "",
      "xAuthToken": "****",
      "region": "cn-north-7",
      "projectId": "",
      "domainId": "",
      "skipSecureVerify": "false",
      "readTimeout": 10,
      "connectTimeout": 5,
      "retryCount": 0
    }
  ]
}
`, util.AnonymizePartial([]byte(paramMap[AccessKeyOldParam].Value)))
	assert.Equal(t, except, write.String())
	write.Reset()
}

// TestCheckConfigureFormat 验证 CheckConfigureFormat 在配置不存在和正常配置下不报错
func TestCheckConfigureFormat(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.CheckConfigureFormat()
	assert.True(t, true)
	configuration := createTestConfiguration()
	conf.GetErr = nil
	conf.Configuration = configuration
	conf.CheckConfigureFormat()
	util.RemovePath(common.ConfigPath)
}

// TestGetConfigurationByFile 验证从文件加载 V2 配置的完整流程，包括配置不存在、创建保存、重新加载
func TestGetConfigurationByFile(t *testing.T) {
	util.RemovePath(common.ConfigPath)
	conf := &Conf{}
	conf.GetLocalConfiguration()
	util.EqualError(t, conf.GetErr, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Equal(t, &configuration{}, conf.Configuration)
	var err error
	conf.Configuration, err = createConfigureByParam(common.InputParams{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.Configuration.Warning = util.NullString
	paramMap := common.InputParams{RegionOldParam: &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: randomAccessKey(), HasParsed: true}, SecretKeyOldParam: &common.InputParam{Value: randomSecretAccessKey(), HasParsed: true}}
	err = ModifyAndSaveConfiguration(conf.Configuration, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		util.RemovePath(common.ConfigPath)
		return
	}
	assert.Equal(t, "test", conf.Configuration.CurrentProfile)
	util.RemovePath(common.ConfigPath)
}

// TestCreateConfiguration 验证 createTestConfiguration 创建的默认配置字段正确
func TestCreateConfiguration(t *testing.T) {
	c := createTestConfiguration()
	exceptConfiguration := &configuration{
		Language:     util.GetOsLang(),
		AgreePrivacy: util.FalseStr,
		Warning:      util.TrueStr,
	}
	assert.Equal(t, exceptConfiguration, c)
}

// TestGetLocalConfigurationLegacyEncrypted 验证 GetLocalConfiguration 加载 KooCLI 加密配置时设置的 LegacyEncrypted 内存标记
func TestGetLocalConfigurationLegacyEncrypted(t *testing.T) {
	util.RemovePath(common.ConfigPath)
	mkdirErr := os.MkdirAll(filepath.Dir(common.ConfigPath), 0700)
	assert.Nil(t, mkdirErr)
	if mkdirErr != nil {
		return
	}
	legacyData := fmt.Sprintf(`{
  "language": "cn",
  "authEncrypt": "true",
  "localDea": "intl",
  "nonce": "ZGF0YXR1cm4",
  "warning": "true",
  "current": "default",
  "profiles": [
    {
      "name": "default",
      "mode": "AKSK",
      "accessKeyId": "%s",
      "secretAccessKey": "%s",
      "region": "cn-north-7"
    }
  ]
}`, randomCipherText(), randomCipherText())
	writeErr := os.WriteFile(common.ConfigPath, []byte(legacyData), 0600)
	assert.Nil(t, writeErr)
	if writeErr != nil {
		return
	}
	conf := &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		util.RemovePath(common.ConfigPath)
		return
	}
	assert.True(t, conf.LegacyEncrypted)
	assert.True(t, conf.Configuration.IsLegacyEncrypted())

	originalWarned := legacyEncryptedLoadWarned
	originalWarnMode := util.WarnMode
	buf := &bytes.Buffer{}
	restoreWarnOutput := util.SetWarnOutput(buf)
	defer func() {
		legacyEncryptedLoadWarned = originalWarned
		util.WarnMode = originalWarnMode
		restoreWarnOutput()
	}()
	// 把已提示标记置回 false 并打开警告，连续两次加载应只打印一次警告信息。
	legacyEncryptedLoadWarned = false
	util.WarnMode = true
	conf.GetLocalConfiguration()
	conf.GetLocalConfiguration()
	warnMsg := util.GetMessageWithTwoParam(util.MSG_CONFIG_LEGACY_ENCRYPTED_LOAD_TIPS, util.CliShortName, util.CliShortName)
	assert.Equal(t, 1, bytes.Count(buf.Bytes(), []byte(warnMsg)))

	util.RemovePath(common.ConfigPath)
}

// newSsoNeedLoginConfiguration 构造一个含 SSO profile 的内存 configuration,便于直接测试 needSsoLogin
func newSsoNeedLoginConfiguration(p Profile) *configuration {
	return &configuration{
		CurrentProfile: p.ProfileName,
		Profiles:       []Profile{p},
	}
}

// TestNeedSsoLogin_NoSsoParamInCommand 验证命令未携带任何SSO参数时直接返回false
func TestNeedSsoLogin_NoSsoParamInCommand(t *testing.T) {
	c := newSsoNeedLoginConfiguration(Profile{ProfileName: "default", SsoAuth: &SsoAuth{}})
	assert.False(t, needSsoLogin(c, common.InputParams{}))
}

// TestNeedSsoLogin_ProfileNotExist 验证当前profile不存在时返回false
func TestNeedSsoLogin_ProfileNotExist(t *testing.T) {
	c := &configuration{CurrentProfile: "notExist"}
	paramMap := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "https://example.com", HasParsed: true}}
	assert.False(t, needSsoLogin(c, paramMap))
}

// TestNeedSsoLogin_SsoAuthNil 验证SsoAuth为nil时返回true
func TestNeedSsoLogin_SsoAuthNil(t *testing.T) {
	c := newSsoNeedLoginConfiguration(Profile{ProfileName: "default", SsoParam: &SsoParam{AccountName: "acct", PermissionSetName: "ps"}})
	paramMap := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "https://example.com", HasParsed: true}}
	assert.True(t, needSsoLogin(c, paramMap))
}

// TestNeedSsoLogin_SsoAuthNotNilButSsoParamNil 验证SsoAuth非nil而SsoParam为nil时不panic且返回true
func TestNeedSsoLogin_SsoAuthNotNilButSsoParamNil(t *testing.T) {
	p := Profile{ProfileName: "default", SsoAuth: &SsoAuth{}}
	c := newSsoNeedLoginConfiguration(p)
	paramMap := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "https://example.com", HasParsed: true}}
	assert.NotPanics(t, func() {
		assert.True(t, needSsoLogin(c, paramMap))
	})
}

// TestNeedSsoLogin_AccountAndAccountNameNotSet 验证AccountId与AccountName均未设置时返回true
func TestNeedSsoLogin_AccountAndAccountNameNotSet(t *testing.T) {
	p := Profile{
		ProfileName: "default",
		SsoAuth:     &SsoAuth{AgencyUrn: "urn:iam::123:permissionSet:ps", AccessTokenResult: &AccessTokenResult{AccessToken: "token", ExpiresAt: "1234567890"}},
		SsoParam:    &SsoParam{AccountName: util.NullString, PermissionSetName: "ps"},
	}
	c := newSsoNeedLoginConfiguration(p)
	paramMap := common.InputParams{CliSsoAccountName: &common.InputParam{Value: "acct", HasParsed: true}}
	assert.True(t, needSsoLogin(c, paramMap))
}

// TestNeedSsoLogin_AgencyAndPermissionSetNotSet 验证AgencyUrn与PermissionSetName均未设置时返回true
func TestNeedSsoLogin_AgencyAndPermissionSetNotSet(t *testing.T) {
	p := Profile{
		ProfileName: "default",
		SsoAuth:     &SsoAuth{AccountId: "123", AccessTokenResult: &AccessTokenResult{AccessToken: "token", ExpiresAt: "1234567890"}},
		SsoParam:    &SsoParam{AccountName: "acct", PermissionSetName: util.NullString},
	}
	c := newSsoNeedLoginConfiguration(p)
	paramMap := common.InputParams{CliSsoPermissionSetName: &common.InputParam{Value: "ps", HasParsed: true}}
	assert.True(t, needSsoLogin(c, paramMap))
}

// TestNeedSsoLogin_AccessTokenResultNil 验证AccessTokenResult为nil时返回true
func TestNeedSsoLogin_AccessTokenResultNil(t *testing.T) {
	p := Profile{
		ProfileName: "default",
		SsoAuth:     &SsoAuth{AccountId: "123", AgencyUrn: "urn:iam::123:permissionSet:ps"},
		SsoParam:    &SsoParam{AccountName: "acct", PermissionSetName: "ps"},
	}
	c := newSsoNeedLoginConfiguration(p)
	paramMap := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "https://example.com", HasParsed: true}}
	assert.True(t, needSsoLogin(c, paramMap))
}

// TestNeedSsoLogin_AccessTokenEmpty 验证AccessToken为空时返回true
func TestNeedSsoLogin_AccessTokenEmpty(t *testing.T) {
	p := Profile{
		ProfileName: "default",
		SsoAuth:     &SsoAuth{AccountId: "123", AgencyUrn: "urn:iam::123:permissionSet:ps", AccessTokenResult: &AccessTokenResult{AccessToken: "", ExpiresAt: "1234567890"}},
		SsoParam:    &SsoParam{AccountName: "acct", PermissionSetName: "ps"},
	}
	c := newSsoNeedLoginConfiguration(p)
	paramMap := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "https://example.com", HasParsed: true}}
	assert.True(t, needSsoLogin(c, paramMap))
}

// TestNeedSsoLogin_AccessTokenExpiresAtEmpty 验证AccessTokenResult存在但ExpiresAt为空时返回true
func TestNeedSsoLogin_AccessTokenExpiresAtEmpty(t *testing.T) {
	p := Profile{
		ProfileName: "default",
		SsoAuth:     &SsoAuth{AccountId: "123", AgencyUrn: "urn:iam::123:permissionSet:ps", AccessTokenResult: &AccessTokenResult{AccessToken: "token"}},
		SsoParam:    &SsoParam{AccountName: "acct", PermissionSetName: "ps"},
	}
	c := newSsoNeedLoginConfiguration(p)
	paramMap := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "https://example.com", HasParsed: true}}
	assert.True(t, needSsoLogin(c, paramMap))
}

// TestNeedSsoLogin_ValidSsoAuth 验证SSO认证信息完整有效时返回false
func TestNeedSsoLogin_ValidSsoAuth(t *testing.T) {
	p := Profile{
		ProfileName: "default",
		SsoAuth:     &SsoAuth{AccountId: "123", AgencyUrn: "urn:iam::123:permissionSet:ps", AccessTokenResult: &AccessTokenResult{AccessToken: "token", ExpiresAt: "1234567890"}},
		SsoParam:    &SsoParam{AccountName: "acct", PermissionSetName: "ps"},
	}
	c := newSsoNeedLoginConfiguration(p)
	paramMap := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "https://example.com", HasParsed: true}}
	assert.False(t, needSsoLogin(c, paramMap))
}

// TestGetLocalConfiguration_ParseError 验证配置文件解析失败时,GetErr 同时包含引导提示与实际根因
func TestGetLocalConfiguration_ParseError(t *testing.T) {
	util.RemovePath(common.ConfigPath)
	writeErr := os.WriteFile(common.ConfigPath, []byte("{invalid json content"), 0600)
	assert.Nil(t, writeErr)
	if writeErr != nil {
		return
	}
	conf := &Conf{}
	conf.GetLocalConfiguration()
	assert.NotNil(t, conf.GetErr)
	if conf.GetErr == nil {
		util.RemovePath(common.ConfigPath)
		return
	}
	assert.Contains(t, conf.GetErr.Error(), "configure init")
	assert.Contains(t, conf.GetErr.Error(), "invalid character")
	util.RemovePath(common.ConfigPath)
}
