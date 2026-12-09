// Package system
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"hwcloudcli/common"
	"hwcloudcli/config"
	"io"
)

const (
	randomCliPathLen = 12             // 下载cli的临时目录的名称长度
	tooBigSingleSize = int64(5 << 20) // 解压离线数据包时，支持单个文件不超过5MB
	tooBigTotalSize  = int64(1 << 30) // 解压离线数据包时，支持累计文件大小不超过1GB
	tooManyFiles     = int(1 << 10)   // 解压离线数据包时，支持文件总数不超过1024个
)

var (
	codelabsDomain              = "https://codelabs.cn-north-4.myhuaweicloud.com"
	codelabsTemplateDetailUrl   = "https://codelabs.developer.huaweicloud.com/api/v1/tenant/code-samples/" // 单个模板网页链接
	CliToolUrl                  string
	DepositoryUrl               = "https://github.com/baixinsui/huaweicloud-cli"
	codelabsListCodeSamples     = codelabsDomain + "/v1/code-samples?product_short=HCloud%20CLI,huaweicloud-cli" // 查询模板列表
	codelabsDownloadTemplateUrl = codelabsDomain + "/v1/templates/{template_id}/zip/download"                    // 下载模板
)

var (
	autoCompleteOperationHelpMap = map[string]func(io.Writer){
		config.On:  autoCompleteOnHelp,
		config.Off: autoCompleteOffHelp,
	}

	templateOperationHelpMap = map[string]func(io.Writer){
		config.ListOperation:     templateListHelp,
		config.DownloadOperation: templateDownloadHelp,
	}

	templateOperations = map[string]func(paramMap common.InputParams) error{
		config.ListOperation:     templateList,
		config.DownloadOperation: templateDownload,
	}

	logOperationHelpMap = map[string]func(io.Writer){
		config.SetOperation:  logSetHelp,
		config.ShowOperation: logShowHelp,
	}
)
