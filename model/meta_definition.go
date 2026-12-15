// Package model
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package model

import (
	"github.com/chnsz/go-prompt"

	"hwcloudcli/common"
)

// ServiceDefinition 云服务定义
type ServiceDefinition struct {
	Service  prompt.Suggest
	Category string
	IsGlobal bool
}

// OperationList Operation 列表
type OperationList struct {
	UpdateTime int64                          `json:"updateTime"`
	IsMultiple bool                           `json:"isMultiple"`
	ApiList    map[string]OperationDefinition `json:"apiList,omitempty"`
}

// OperationDefinition 单个 Operation 定义（ApiList 以展示 key 为键：多版本 name/info_version、单版本 name；
// 版本信息可从 key 推导，Suggests 仅用于补全描述）
type OperationDefinition struct {
	Name     string
	Suggests map[string]string
}

// EndpointList 接入点列表
type EndpointList struct {
	Service    string               `json:"service"`
	GroupList  []EndpointDefinition `json:"groupInfo"`
	UpdateTime int64                `json:"updateTime"`
}

// EndpointDefinition 单个区域接入点定义
type EndpointDefinition struct {
	Region    string   `json:"region"`
	GroupId   string   `json:"groupId"`
	Endpoint  string   `json:"endpoint,omitempty"`
	Endpoints []string `json:"endpoints,omitempty"`
}

// ApiResponseField 响应结构字段（展平，Name 为 . 分隔嵌套路径）
type ApiResponseField struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Usage string `json:"usage,omitempty"`
}

// ApiResponse 单个 API 响应定义
type ApiResponse struct {
	StatusCode  string             `json:"status_code"`           // HTTP 状态码，如 200
	Description string             `json:"description,omitempty"` // 响应说明
	Example     interface{}        `json:"example,omitempty"`     // 响应示例（来自 responses.<code>.examples / content.example）
	Schema      []ApiResponseField `json:"schema,omitempty"`      // 响应字段结构（成功响应，展平）
}

// ApiDefinition 单个 API 详情定义
type ApiDefinition struct {
	Params      []common.InnerParam
	Description string
	Request     CLIRequest
	Response    []ApiResponse `json:"Response,omitempty"`
	GroupId     string
	UpdateTime  int64
	CLIVersion  string
}

const (
	XmlContentType      = "application/xml"
	AddSign             = "&"
	MultiOpsStandardLen = 2
	TagXml              = "xml"
	TagBody             = "body"
	TagOneOf            = "oneOf"
	TagAnyOf            = "anyOf"
)

type ParamSlice []common.InnerParam

// Len 返回长度值
func (p ParamSlice) Len() int {
	return len(p)
}

// Swap 重写交换方法
func (p ParamSlice) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

// Less 重写排序方法
func (p ParamSlice) Less(i, j int) bool {
	if p[i].Required && p[j].Required {
		return p[i].GetParamName() < p[j].GetParamName()
	}

	if p[i].Required {
		return true
	}

	if p[j].Required {
		return false
	}

	return p[i].GetParamName() < p[j].GetParamName()
}
