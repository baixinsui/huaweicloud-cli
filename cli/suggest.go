// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"sort"
	"strings"

	"github.com/chnsz/go-prompt"

	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func sortPromptSuggest(result []prompt.Suggest) {
	sort.Slice(result, func(i, j int) bool {
		if result[i].Text == util.ParamPrefix+config.CliRegion {
			return true
		}
		if result[j].Text == util.ParamPrefix+config.CliRegion {
			return false
		}
		iHasPrefix := strings.HasPrefix(result[i].Description, "(required) ")
		jHasPrefix := strings.HasPrefix(result[j].Description, "(required) ")
		if iHasPrefix && jHasPrefix {
			return result[i].Text < result[j].Text
		}

		if iHasPrefix {
			return true
		}

		if jHasPrefix {
			return false
		}

		return result[i].Text < result[j].Text
	})
}

// 返回configure命令的operation提示
func buildConfigureOperateSuggests() []prompt.Suggest {
	configOperationSuggests := []prompt.Suggest{
		{Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS)},
		{Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIPS)},
		{Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIPS)},
		{Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIPS)},
		{Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIPS)},
		{Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIPS)},
		{Text: config.ClearOperation, Description: util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIPS)},
	}
	if util.InteractiveMode {
		configOperationSuggests = configOperationSuggests[1:]
	}
	// SSO 为通用鉴权能力，直接添加 SSO 操作
	configOperationSuggests = append(configOperationSuggests,
		prompt.Suggest{Text: config.SsoOperation, Description: util.GetMessage(util.MSG_CONFIG_SSO_USAGE_TIPS)})
	return configOperationSuggests
}

// 返回auto-complete命令的operation提示
func buildAutoCompleteOperateSuggests() []prompt.Suggest {
	return []prompt.Suggest{
		{Text: config.On, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIPS)},
		{Text: config.Off, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIPS)},
	}
}

func buildLogOperateMap() []prompt.Suggest {
	return []prompt.Suggest{
		{Text: config.SetOperation, Description: util.GetMessage(util.MSG_LOG_SET_USAGE_TIPS)},
		{Text: config.ShowOperation, Description: util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIPS)},
	}
}

func getSystemCommandMap() map[string]string {
	return map[string]string{
		model.ConfigureOperate:    util.GetMessage(util.MSG_CONFIG_HELP_TIPS),
		model.UpdateOperate:       util.GetMessageWithOneParam(util.MSG_UPDATE_USAGE_TIPS, util.CliFullName),
		model.VersionOperate:      util.GetMessage(util.MSG_VERSION_USAGE_TIPS),
		model.AutoCompleteOperate: util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIPS),
		model.LogOperate:          util.GetMessage(util.MSG_LOG_HELP_TIPS),
		model.TemplateOperate:     util.GetMessage(util.MSG_TEMPLATE_HELP_TIPS),
	}
}

func buildSystemCommandSuggest() []prompt.Suggest {
	sysCommands := model.GetSysCommand()
	systemCommandMap := getSystemCommandMap()
	var systemCommandSuggest []prompt.Suggest
	for _, sysCommand := range sysCommands {
		if sysCommandDesc, ok := systemCommandMap[sysCommand]; ok {
			systemCommandSuggest = append(systemCommandSuggest, prompt.Suggest{Text: sysCommand, Description: sysCommandDesc})
		}
	}
	return systemCommandSuggest
}

func buildTemplateOperateSuggests() []prompt.Suggest {
	return []prompt.Suggest{
		{Text: config.ListOperation, Description: util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIPS)},
		{Text: config.DownloadOperation, Description: util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIPS)},
	}
}
