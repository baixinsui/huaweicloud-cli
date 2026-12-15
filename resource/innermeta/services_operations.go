// Package innermeta
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package innermeta

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/chnsz/go-prompt"

	"hwcloudcli/model"
)

// root 返回嵌入数据根文件系统（resource/innermeta/embedded/）
func root() fs.FS {
	sub, err := fs.Sub(Embedded, "embedded")
	if err != nil {
		panic("embedded: 嵌入数据缺失: " + err.Error())
	}
	return sub
}

// ---- 索引模型（数据文件：resource/innermeta/embedded/services/services_operations.json） ----

// serviceIndex services_operations.json（resource/innermeta/embedded/services/services_operations.json）根结构
type serviceIndex struct {
	Services []service `json:"services"`
	// byKey 小写展示名/短名到 Services 下标的索引，用于 O(1) 查找
	byKey map[string]int
}

// service 单个云服务索引条目（数据文件：resource/innermeta/embedded/services/services_operations.json）
type service struct {
	Name           string      `json:"name"`
	ProductShort   string      `json:"product_short"`
	IsGlobal       bool        `json:"is_global"`
	IsMultiVersion bool        `json:"is_multi_version"`
	Versions       []string    `json:"versions"`
	Operations     []operation `json:"operations"`
	Endpoints      []endpoint  `json:"endpoints"`
}

// operation 单个 Operation 索引条目（数据文件：resource/innermeta/embedded/services/services_operations.json）
type operation struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	InfoVersion string `json:"info_version"`
	CNJSON      string `json:"cn_json"`
	ENJSON      string `json:"en_json"`
}

// endpoint 区域接入点条目（数据文件：resource/innermeta/embedded/services/services_operations.json）
type endpoint struct {
	RegionID  string   `json:"region_id"`
	Endpoints []string `json:"endpoints"`
}

// ---- 对外数据模型（来源：resource/innermeta/embedded/services/services_operations.json） ----

// ServiceInfo 离线模式云服务条目（来源：resource/innermeta/embedded/services/services_operations.json）
type ServiceInfo struct {
	Name           string
	ProductShort   string
	IsGlobal       bool
	IsMultiVersion bool
	Versions       []string
	Operations     []OperationInfo
	// keyIndex 展示 key（name/info_version 或 name）到 Operations 下标的索引，精确匹配 O(1)
	keyIndex map[string]int
}

// OperationInfo 离线模式 Operation 条目（来源：resource/innermeta/embedded/services/services_operations.json）
type OperationInfo struct {
	Key         string // 展示/匹配 Key：多版本 name/info_version，单版本 name
	Name        string // OperationID
	InfoVersion string // 所属版本（如 v2）
	CNJSON      string // 中文展开详情 JSON 文件名（如 AddBlackWhiteIpList_v1.json）
	ENJSON      string // 英文展开详情 JSON 文件名（如 AddBlackWhiteIpList_v1_en.json）
}

// EndpointInfo 离线模式区域接入点（来源：resource/innermeta/embedded/services/services_operations.json）
type EndpointInfo struct {
	RegionID  string
	Endpoints []string
}

// ---- services_operations.json 读取 ----

// serviceOperationsIndexFile 内嵌云服务操作索引文件名
const serviceOperationsIndexFile = "services/services_operations.json"

var (
	serviceIndexCache *serviceIndex
	serviceIndexErr   error
	serviceIndexOnce  sync.Once
)

// loadServiceIndex 返回解析后的嵌入服务索引（首次调用解析一次，后续复用缓存）
// （数据文件：resource/innermeta/embedded/services/services_operations.json）
func loadServiceIndex() (*serviceIndex, error) {
	serviceIndexOnce.Do(func() {
		serviceIndexCache, serviceIndexErr = readServiceIndex()
	})
	return serviceIndexCache, serviceIndexErr
}

// readServiceIndex 读取并解析嵌入的 services_operations.json，并构建服务名查找索引
func readServiceIndex() (*serviceIndex, error) {
	data, err := fs.ReadFile(root(), serviceOperationsIndexFile)
	if err != nil {
		return nil, fmt.Errorf("读取内置元数据索引失败: %w", err)
	}
	var idx serviceIndex
	if err = json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("解析内置元数据索引失败: %w", err)
	}
	if len(idx.Services) == 0 {
		return nil, fmt.Errorf("内置元数据索引为空")
	}
	idx.byKey = make(map[string]int, len(idx.Services)*2)
	for i, svc := range idx.Services {
		idx.byKey[strings.ToLower(svc.ProductShort)] = i
		idx.byKey[strings.ToLower(svc.Name)] = i
	}
	return &idx, nil
}

// listServices 返回全部云服务条目（跳过无有效 Operation 的服务），
// 数据来源：resource/innermeta/embedded/services/services_operations.json
func listServices() ([]ServiceInfo, error) {
	idx, err := loadServiceIndex()
	if err != nil {
		return nil, err
	}
	services := make([]ServiceInfo, 0, len(idx.Services))
	for _, svc := range idx.Services {
		if svc.ProductShort == "" || len(svc.Operations) == 0 {
			continue
		}
		services = append(services, toServiceInfo(svc))
	}
	if len(services) == 0 {
		return nil, fmt.Errorf("内置元数据中无可用云服务")
	}
	return services, nil
}

// getService 按展示名/短名（忽略大小写）查找云服务，
// 数据来源：resource/innermeta/embedded/services/services_operations.json
func getService(serviceName string) (ServiceInfo, error) {
	idx, err := loadServiceIndex()
	if err != nil {
		return ServiceInfo{}, err
	}
	if i, ok := idx.byKey[strings.ToLower(serviceName)]; ok {
		return toServiceInfo(idx.Services[i]), nil
	}
	return ServiceInfo{}, fmt.Errorf("未找到云服务[%s]", serviceName)
}

// getOperations 返回云服务各版本 Operation 列表（含版本信息），
// 数据来源：resource/innermeta/embedded/services/services_operations.json
func getOperations(serviceName string) ([]OperationInfo, []string, error) {
	info, err := getService(serviceName)
	if err != nil {
		return nil, nil, err
	}
	return info.Operations, info.Versions, nil
}

// getEndpoints 返回云服务各区域接入点，
// 数据来源：resource/innermeta/embedded/services/services_operations.json
func getEndpoints(serviceName string) ([]EndpointInfo, error) {
	svc, err := findService(serviceName)
	if err != nil {
		return nil, err
	}
	endpoints := make([]EndpointInfo, 0, len(svc.Endpoints))
	for _, ep := range svc.Endpoints {
		if ep.RegionID == "" {
			continue
		}
		endpoints = append(endpoints, EndpointInfo{RegionID: ep.RegionID, Endpoints: ep.Endpoints})
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("云服务[%s]无可用接入点", serviceName)
	}
	return endpoints, nil
}

// isGlobal 判断云服务是否为全局服务（数据来源：resource/innermeta/embedded/services/services_operations.json）
func isGlobal(serviceName string) bool {
	svc, err := findService(serviceName)
	return err == nil && svc.IsGlobal
}

// findService 按展示名/短名查找原始索引条目
// （数据来源：resource/innermeta/embedded/services/services_operations.json）
func findService(serviceName string) (service, error) {
	idx, err := loadServiceIndex()
	if err != nil {
		return service{}, err
	}
	if i, ok := idx.byKey[strings.ToLower(serviceName)]; ok {
		return idx.Services[i], nil
	}
	return service{}, fmt.Errorf("未找到云服务[%s]", serviceName)
}

// toServiceInfo 索引条目转对外模型（数据来源：resource/innermeta/embedded/services/services_operations.json）
func toServiceInfo(svc service) ServiceInfo {
	info := ServiceInfo{
		Name:           svc.Name,
		ProductShort:   svc.ProductShort,
		IsGlobal:       svc.IsGlobal,
		IsMultiVersion: svc.IsMultiVersion,
		Versions:       append([]string(nil), svc.Versions...),
		Operations:     make([]OperationInfo, 0, len(svc.Operations)),
		keyIndex:       make(map[string]int, len(svc.Operations)),
	}
	for i, op := range svc.Operations {
		info.Operations = append(info.Operations, OperationInfo{Key: op.Key, Name: op.Name, InfoVersion: op.InfoVersion, CNJSON: op.CNJSON, ENJSON: op.ENJSON})
		info.keyIndex[op.Key] = i
	}
	return info
}

// ---- 领域模型加载（数据来源：resource/innermeta/embedded/services/services_operations.json） ----

// loadServices 加载云服务列表（跳过无有效 Operation 的服务）为领域模型
func loadServices() ([]model.ServiceDefinition, error) {
	services, err := listServices()
	if err != nil {
		return nil, err
	}
	defs := make([]model.ServiceDefinition, 0, len(services))
	for _, svc := range services {
		defs = append(defs, model.ServiceDefinition{
			Service:  prompt.Suggest{Text: svc.ProductShort, Description: svc.Name},
			Category: "products",
			IsGlobal: svc.IsGlobal,
		})
	}
	if len(defs) == 0 {
		return nil, fmt.Errorf("内置元数据中无可用云服务")
	}
	return defs, nil
}

// loadOperations 加载云服务 Operation 列表（ApiList 以展示 key 为键：
// 多版本 name/info_version、单版本 name），并设置 command.IsMultipleVersion
func loadOperations(command *model.Command) (*model.OperationList, error) {
	info, err := getService(command.Service)
	if err != nil {
		return nil, err
	}
	if len(info.Operations) == 0 {
		return nil, fmt.Errorf("云服务[%s]无可用操作", command.Service)
	}
	command.IsMultipleVersion = info.IsMultiVersion
	operationList := &model.OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]model.OperationDefinition{}}
	for _, op := range info.Operations {
		operationList.ApiList[op.Key] = model.OperationDefinition{
			Name:     op.Name,
			Suggests: map[string]string{op.InfoVersion: op.Name},
		}
	}
	return operationList, nil
}

// loadServiceEndpoints 加载云服务各区域接入点
func loadServiceEndpoints(command *model.Command) (*model.EndpointList, error) {
	endpoints, err := getEndpoints(command.Service)
	if err != nil {
		return nil, err
	}
	endpointList := &model.EndpointList{Service: command.Service, GroupList: make([]model.EndpointDefinition, 0)}
	for _, ep := range endpoints {
		e := model.EndpointDefinition{Region: ep.RegionID, Endpoints: ep.Endpoints}
		if len(e.Endpoints) > 0 {
			e.Endpoint = e.Endpoints[0]
		}
		endpointList.GroupList = append(endpointList.GroupList, e)
	}
	if len(endpointList.GroupList) == 0 {
		return nil, fmt.Errorf("云服务[%s]无可用接入点", command.Service)
	}
	return endpointList, nil
}
