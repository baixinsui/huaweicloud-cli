// Package system
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	neturl "net/url"
	"os"
	"path/filepath"
	"strings"

	"hwcloudcli/model"
	"hwcloudcli/util"
)

// GetDownloadParam 返回下载包对应的系统类型、文件类型及 Content-Type
func GetDownloadParam() (systemType, fileType, contentType string) {
	if util.IsWindows() {
		systemType = "windows"
		fileType = "zip"
		contentType = "application/zip"
		return
	}
	systemType = "linux"
	if util.IsMacOS() {
		systemType = "darwin"
	}
	fileType = "tar.gz"
	contentType = "application/gzip"
	return
}

// SendRequestToRemoteRepo 发送请求到远程仓库并返回响应体
func SendRequestToRemoteRepo(url string, contentType string) ([]byte, error) {
	request, err := http.NewRequest(util.GetMethod, url, nil)
	if err != nil {
		return nil, util.CliTagError(err)
	}

	request.URL.Scheme = model.HttpsScheme
	request.Header.Add(util.HeaderContentType, contentType)
	response, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, util.OpenApiTagError(err)
	}
	body, err := util.GetResponseBody(response, true)
	if err != nil {
		return nil, util.OpenApiTagError(err)
	}
	return body, nil
}

// 将源zip文件中的数据写入目标目录的对应文件中
func copyZipFile(rsFile *zip.File, tgPath string, perm os.FileMode) (int64, error) {
	uncompressedSize64 := int64(rsFile.UncompressedSize64)
	rsReader, err := rsFile.Open()
	if err != nil {
		return uncompressedSize64, err
	}
	defer func() { _ = rsReader.Close() }()
	return copyFile(rsReader, tgPath, uncompressedSize64, perm)
}

// 将源tar.gz文件中的数据写入目标目录的对应文件中
func copyGzipFile(rsReader io.Reader, tgPath string, copySize int64, perm os.FileMode) error {
	_, err := copyFile(rsReader, tgPath, copySize, perm)
	return err
}

// 将源文件中的数据写入目标目录的对应文件中
func copyFile(rsReader io.Reader, tgPath string, copySize int64, perm os.FileMode) (int64, error) {
	targetFile, err := os.OpenFile(tgPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return copySize, errors.New(util.GetMessageWithTwoParam(util.MSG_WRITE_FILE_ERROR, tgPath, util.HandleOpenFileOrWriteFileByNoStatError(err)))
	}
	defer func() { _ = targetFile.Close() }()
	// 从压缩流中把内容复制到目的文件中，io.CopyN 拷贝已知大小，防止数据被篡改
	written, err := io.CopyN(targetFile, rsReader, copySize)
	if err != nil {
		return written, errors.New(util.GetMessageWithTwoParam(util.MSG_WRITE_FILE_ERROR, tgPath, util.HandleWriteOrCopyToOpenFileByNoStatError(err)))
	}
	return written, nil
}

// GetShaValue 获取对应的sha256文件用于校验包完整性
func GetShaValue(url, contentType string) (string, error) {
	body, err := SendRequestToRemoteRepo(url, contentType)
	if err != nil {
		return util.NullString, err
	}

	return strings.Split(string(body), util.OneSpaceStr)[0], nil
}

// CalShaValue 计算数据体的sha256值
func CalShaValue(body []byte) (string, error) {
	h := sha256.New()
	_, err := h.Write(body)
	if err != nil {
		return util.NullString, err
	}
	calValue := hex.EncodeToString(h.Sum(nil))

	return calValue, nil
}

// 升级/下载压缩包时，创建临时目录保存response的body
func makeTempPath() string {
	randomPath, err := util.GenerateRandomData(randomCliPathLen)
	if err != nil {
		randomPath = util.CliShortName
	}
	tempDir := filepath.Join(os.TempDir(), randomPath)
	if err = util.MakeDirIfNotExist(tempDir); err != nil {
		tempDir = os.TempDir()
	}
	return tempDir
}

// WritePackageToTempPath 下载压缩包至临时目录
func WritePackageToTempPath(body []byte, fileName string) (string, error) {
	tempDir := makeTempPath()
	tempPath := filepath.Join(tempDir, fileName)
	err := os.WriteFile(tempPath, body, 0600)
	if err != nil {
		// 删除创建的临时文件目录
		removeTempPath(tempDir)
		return util.NullString, errors.New(util.GetMessageWithTwoParam(util.MSG_WRITE_FILE_IN_TEMP_PATH_ERROR, tempPath, util.HandleOpenFileOrWriteFileByNoStatError(err)))
	}
	return tempPath, nil
}

// RemoveTempCompressedPackage 删除压缩包及其临时目录
func RemoveTempCompressedPackage(zipTempPath string) {
	util.RemovePath(zipTempPath)
	removeTempPath(filepath.Dir(zipTempPath))
}

// 根据实际情况判断是否删除该临时目录
func removeTempPath(tempPath string) {
	if tempPath != os.TempDir() {
		util.RemovePath(tempPath)
	}
}

// SetDependencyRequestUrl 赋值GitHub Releases相关请求地址
func SetDependencyRequestUrl() error {
	// beta环境的仓库地址特殊，暂不校验
	if !util.IsBetaEnvironment() && !isAllowReqUrl(DepositoryUrl) {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, DepositoryUrl))
	}
	CliToolUrl = DepositoryUrl + "/releases/download/"
	return nil
}

func isAllowReqUrl(reqUrl string) bool {
	// 校验请求协议与地址
	if !strings.HasPrefix(reqUrl, model.HttpsScheme) {
		return false
	}
	parsed, err := neturl.Parse(reqUrl)
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	return host == "github.com" ||
		host == "huaweicloud.com" || strings.HasSuffix(host, ".huaweicloud.com") ||
		host == "huawei.com" || strings.HasSuffix(host, ".huawei.com")
}
