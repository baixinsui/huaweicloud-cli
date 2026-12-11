// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func TestUpdateOperationHelp(t *testing.T) {
	updateOperationHelp(write)
	result := write.String()
	assert.Contains(t, result, "Copyright (c) "+strconv.Itoa(time.Now().Year())+" Huawei Technologies Co., Ltd.")
	assert.Contains(t, result, util.GetMessageWithOneParam(util.MSG_UPDATE_USAGE_TIPS, util.CliFullName))
	assert.Contains(t, result, util.CliShortName+" update [--"+config.CliProfile+"=profileName --"+config.CliSkipSecureVerify+"=false]")
	assert.Contains(t, result, util.ParamPrefix+config.CliSkipSecureVerify)
	assert.Contains(t, result, util.ParamPrefix+config.CliProfile)
	assert.Contains(t, result, util.ParamPrefix+config.CliReadTimeout)
	assert.Contains(t, result, util.ParamPrefix+config.CliConnectTimeout)
	write.Reset()
}

func TestTemplateHelp(t *testing.T) {
	templateHelp(write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_TEMPLATE_HELP_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" template <operation> --param1=value1 ...")
	write.Reset()
}

func TestTemplateOperationHelp(t *testing.T) {
	templateOperationHelp("list", write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" template list [--cli-output=table --cli-query=templates]")
	write.Reset()

	templateOperationHelp("download", write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" template download --template-id=templateId [--download-path=downloadPath]")
	assert.Contains(t, write.String(), "--template-id")
	assert.Contains(t, write.String(), "--download-path")
	write.Reset()
}

func TestLogOperationHelp(t *testing.T) {
	LogOperationHelp(write)
	copyright := "\n" + util.CliFullName + " (" + util.CliVersion + ") - Copyright (c) " + strconv.Itoa(time.Now().Year()) + " Huawei Technologies Co., Ltd."
	expect := "\n\n" + util.GetMessage(util.MSG_DESCRIPTION_TIPS) + "\n  " + util.GetMessage(util.MSG_LOG_HELP_TIPS) +
		"\n\n" + util.GetMessage(util.MSG_USAGE_TIPS) + "\n  " + util.CliShortName + " log <operation>\n\n" + util.GetMessage(util.MSG_AVAILABLE_OPERATIONS_TIPS) + "\n"
	if util.IsWindows() {
		assert.Contains(t, write.String(), copyright)
		assert.Contains(t, write.String(), expect)
	} else {
		assert.Contains(t, write.String(), copyright)
		assert.Contains(t, write.String(), expect+"  set\n  show\n")
	}
	write.Reset()
}

func TestLogDetailOperationHelp(t *testing.T) {
	LogDetailOperationHelp(config.SetOperation, write)
	expect := `
` + util.GetMessage(util.MSG_PARAMS_TIPS) + `
  --level
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_LOG_LEVEL_USAGE_TIPS, util.BracketJoined(config.GetLevelList())) + `
  --max-file-size
    optional    int       ` + util.GetMessageWithThreeParam(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIPS, strconv.Itoa(config.MinFileSizeValue),
		strconv.Itoa(config.MaxFileSizeValue), strconv.Itoa(util.DefaultFileSizeValue)) + `
  --max-file-num
    optional    int       ` + util.GetMessageWithOneParam(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIPS, strconv.Itoa(util.DefaultFileNumValue)) + `
  --retention-period
    optional    int       ` + util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIPS) + `
`
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n  "+util.GetMessage(util.MSG_LOG_SET_USAGE_TIPS))
	assert.Contains(t, write.String(), fmt.Sprintf("%s\n  %s log set --level=info --param1=value1 ...", util.GetMessage(util.MSG_USAGE_TIPS), util.CliShortName))
	assert.Contains(t, write.String(), expect)
	write.Reset()

	LogDetailOperationHelp(config.ShowOperation, write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_DESCRIPTION_TIPS)+"\n  "+util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIPS))
	assert.Contains(t, write.String(), fmt.Sprintf("%s\n  %s log show", util.GetMessage(util.MSG_USAGE_TIPS), util.CliShortName))
	write.Reset()
}
