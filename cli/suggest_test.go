// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"testing"

	"github.com/chnsz/go-prompt"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestSortPromptSuggest_Operation(t *testing.T) {
	suggestList := []prompt.Suggest{
		{Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS)},
		{Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIPS)},
		{Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIPS)},
		{Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIPS)},
	}
	sortPromptSuggest(suggestList)
	expectedResult := []prompt.Suggest{
		{Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS)},
		{Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIPS)},
		{Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIPS)},
		{Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIPS)},
	}
	assert.Equal(t, expectedResult, suggestList)
}

func TestSortPromptSuggest_SysParam(t *testing.T) {
	suggestList := []prompt.Suggest{
		{Text: util.ParamPrefix + model.ApiParamProjectId, Description: model.ApiParamProjectId},
		{Text: util.ParamPrefix + config.CliRegion, Description: config.CliRegion},
	}
	sortPromptSuggest(suggestList)
	assert.Len(t, suggestList, 2)
	if len(suggestList) == 2 {
		assert.Equal(t, util.ParamPrefix+config.CliRegion, suggestList[0].Text)
	}
}

func TestSortPromptSuggest_ApiParam(t *testing.T) {
	suggestList := []prompt.Suggest{
		{Text: "--ag.name", Description: "(required) 委托名"},
		{Text: "--ag.duration", Description: "(required) 委托的期限"},
	}
	sortPromptSuggest(suggestList)
	assert.Len(t, suggestList, 2)
	if len(suggestList) == 2 {
		assert.Equal(t, "--ag.duration", suggestList[0].Text)
	}
}

func TestSortPromptSuggest_RequiredApiParam(t *testing.T) {
	suggestList := []prompt.Suggest{
		{Text: "--ag.name", Description: "(required) 委托名"},
		{Text: "--ag.duration", Description: "委托的期限"},
	}
	sortPromptSuggest(suggestList)
	assert.Len(t, suggestList, 2)
	if len(suggestList) == 2 {
		assert.Equal(t, "--ag.name", suggestList[0].Text)
	}
}

func TestBuildConfigureOperateSuggests(t *testing.T) {
	suggest := buildConfigureOperateSuggests()
	assert.Len(t, suggest, 8)
	if len(suggest) == 8 {
		assert.Equal(t, config.InitOperation, suggest[0].Text)
		assert.Equal(t, util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS), suggest[0].Description)
		assert.Contains(t, suggest, prompt.Suggest{Text: config.SsoOperation,
			Description: util.GetMessage(util.MSG_CONFIG_SSO_USAGE_TIPS)})
	}
}

func TestBuildConfigureOperateSuggests_InteractiveMode(t *testing.T) {
	util.InteractiveMode = true
	suggest := buildConfigureOperateSuggests()
	assert.Len(t, suggest, 7)
	if len(suggest) == 7 {
		assert.NotContains(t, suggest, prompt.Suggest{Text: config.InitOperation,
			Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS)})
	}
	util.InteractiveMode = false
}

func TestBuildAutoCompleteOperateSuggests(t *testing.T) {
	suggest := buildAutoCompleteOperateSuggests()
	assert.Len(t, suggest, 2)
	if len(suggest) == 2 {
		assert.Equal(t, config.On, suggest[0].Text)
		assert.Equal(t, util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIPS), suggest[0].Description)
		assert.Equal(t, config.Off, suggest[1].Text)
		assert.Equal(t, util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIPS), suggest[1].Description)
	}
}

func TestBuildSystemCommandSuggest_Cn(t *testing.T) {
	suggest := buildSystemCommandSuggest()
	assert.Len(t, suggest, 6)
	if len(suggest) == 6 {
		assert.Equal(t, model.ConfigureOperate, suggest[0].Text)
		assert.Equal(t, util.GetMessage(util.MSG_CONFIG_HELP_TIPS), suggest[0].Description)
		assert.Equal(t, model.TemplateOperate, suggest[5].Text)
		assert.Equal(t, util.GetMessage(util.MSG_TEMPLATE_HELP_TIPS), suggest[5].Description)
	}
}
func TestBuildSystemCommandSuggest_Intl(t *testing.T) {
	suggest := buildSystemCommandSuggest()
	assert.Len(t, suggest, 6)
	assert.Contains(t, suggest, prompt.Suggest{Text: model.TemplateOperate,
		Description: util.GetMessage(util.MSG_TEMPLATE_HELP_TIPS)})
}

func TestBuildTemplateOperateSuggests(t *testing.T) {
	suggest := buildTemplateOperateSuggests()
	assert.Len(t, suggest, 2)
	if len(suggest) == 2 {
		assert.Equal(t, config.ListOperation, suggest[0].Text)
		assert.Equal(t, util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIPS), suggest[0].Description)
		assert.Equal(t, config.DownloadOperation, suggest[1].Text)
		assert.Equal(t, util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIPS), suggest[1].Description)
	}
}
