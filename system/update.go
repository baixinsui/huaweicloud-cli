// Package system
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

const (
	releaseDownloadTimeout = 900 * time.Second
	releaseConnectTimeout  = 60 * time.Second
)

var (
	releaseRepoRawURL = "https://github.com/huaweicloud/huaweicloud-cli"

	currentReleaseOS = func() (string, string) { return runtime.GOOS, runtime.GOARCH }

	releaseTagPattern    = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
	releaseSHA256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func runWithReadTimeout(timeout time.Duration, fn func() error) error {
	previousRead := config.TimeoutMap[config.ReadTimeoutOldParam]
	previousConnect := config.TimeoutMap[config.ConnectTimeoutOldParam]
	config.TimeoutMap[config.ReadTimeoutOldParam] = timeout
	config.TimeoutMap[config.ConnectTimeoutOldParam] = releaseConnectTimeout
	defer func() {
		config.TimeoutMap[config.ReadTimeoutOldParam] = previousRead
		config.TimeoutMap[config.ConnectTimeoutOldParam] = previousConnect
	}()
	return fn()
}

func githubRepoBase() *url.URL {
	parsed, err := url.Parse(releaseRepoRawURL)
	if err != nil {
		panic(err)
	}
	return parsed
}

func getCliMode(file string) os.FileMode {
	fileInfo, err := os.Stat(file)
	if err != nil {
		return os.FileMode(0700)
	}

	return fileInfo.Mode()
}

// 从zip中解压二进制文件进行升级
func copyZipCli(rdFile *zip.File, tgPath string, perm os.FileMode) (int64, error) {
	var writtenSize int64
	newCliPath, oldCliPath, err := prepareUpdateCliPath(tgPath)
	if err != nil {
		return writtenSize, err
	}
	writtenSize, err = copyZipFile(rdFile, newCliPath, perm)
	if err != nil {
		return writtenSize, err
	}
	return writtenSize, renameCli(tgPath, oldCliPath, newCliPath)
}

// 为升级准备所需路径
func prepareUpdateCliPath(tgPath string) (string, string, error) {
	cliDir := filepath.Dir(tgPath)
	cliName := filepath.Base(tgPath)
	newCliPath := filepath.Join(cliDir, fmt.Sprintf(".%s.new", cliName))
	oldCliPath := filepath.Join(cliDir, fmt.Sprintf(util.CliOld, cliName))
	// 检查输出到目标路径
	if !validateExtractPath(cliDir, newCliPath) {
		return newCliPath, oldCliPath, errors.New(util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
	}
	return newCliPath, oldCliPath, nil
}

// 从tar.gz中解压二进制文件进行升级
func copyGZipCli(rsReader io.Reader, tgPath string, writtenSize int64, perm os.FileMode) error {
	newCliPath, oldCliPath, err := prepareUpdateCliPath(tgPath)
	if err != nil {
		return err
	}
	err = copyGzipFile(rsReader, newCliPath, writtenSize, perm)
	if err != nil {
		return err
	}
	return renameCli(tgPath, oldCliPath, newCliPath)
}

// 重命名新cli包，删除旧包
func renameCli(tgPath, oldCliPath, newCliPath string) error {
	util.RemovePath(oldCliPath)
	// 备份文件
	err := os.Rename(tgPath, oldCliPath)
	if err != nil {
		return errors.New(util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, tgPath, oldCliPath, util.HandleRenameAfterSaveErr(err)))
	}
	if err = os.Rename(newCliPath, tgPath); err != nil {
		if rollbackErr := os.Rename(oldCliPath, tgPath); rollbackErr != nil {
			return errors.New(util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, oldCliPath, tgPath, util.HandleRenameAfterSaveErr(err)))
		}
		return errors.New(util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, newCliPath, tgPath, util.HandleRenameAfterSaveErr(err)))
	}
	if os.Remove(oldCliPath) != nil {
		util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_UPDATE_DELETE_OLD_CLI_FAILED, oldCliPath))
	}
	return nil
}

func unTarGzPkg(z zipData, fileName string) error {
	srcFile, err := os.Open(fileName)
	if err != nil {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, fileName, util.HandleOpenOrReadAfterOsStatErr(err)))
	}
	defer func() {
		if err := srcFile.Close(); err != nil {
			util.Errorln(util.CliTagError(err))
		}
	}()

	gr, err := gzip.NewReader(srcFile)
	if err != nil {
		return err
	}
	defer func() {
		if err := gr.Close(); err != nil {
			util.Errorln(util.CliTagError(err))
		}
	}()
	z.setGReader(gr)
	return z.unGzip()
}

func (z *updateZip) setGReader(gr *gzip.Reader) {
	z.readers.gReader = gr
}

func (z *updateZip) unGzip() error {
	tr := tar.NewReader(z.readers.gReader)
	var totalFiles int
	var tgPath string
	for {
		readerHeader, err := tr.Next()
		if err != nil && err == io.EOF {
			break
		} else if err != nil {
			return err
		}
		totalFiles++
		// 解压文件的数量限制(最大为1024)，防止内存耗尽
		if totalFiles > tooManyFiles {
			return util.CliTagError(util.GetMessage(util.MSG_UPDATE_COMPRESSED_PKG_TOO_MANY_FILES_ERROR))
		}
		// 拒绝 tar 包中的符号链接/硬链接条目
		if err = rejectTarSymlinkEntry(readerHeader); err != nil {
			return err
		}
		// 检查累计文件大小
		if z.totalSize > tooBigTotalSize {
			return util.CliTagError(util.GetMessage(util.MSG_UPDATE_COMPRESSED_PKG_TOO_BIG_ERROR))
		}
		// 如果是.doc结尾的开源软件使用声明 或者是.md结尾的用户使用说明则解压到 命令行安装目录
		if strings.HasSuffix(readerHeader.Name, ".doc") || strings.HasSuffix(readerHeader.Name, ".md") {
			tgPath = filepath.Join(z.mdPath, readerHeader.Name)
			// 检查输出到目标路径
			if !validateExtractPath(z.mdPath, tgPath) {
				return util.CliTagError(util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
			}
			err = copyGzipFile(tr, tgPath, readerHeader.Size, 0600)
			if err != nil {
				util.Warnln(err.Error())
				continue
			}
		} else {
			err = copyGZipCli(tr, z.cliPath, readerHeader.Size, z.fileMode)
			if err != nil {
				return err
			}
		}
		z.totalSize += readerHeader.Size
	}
	return nil
}

func unZipPkg(z zipData, zipFileName string) error {
	reader, err := zip.OpenReader(zipFileName)
	if err != nil {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, zipFileName, util.HandleOpenOrReadAfterOsStatErr(err)))
	}
	defer func() {
		err := reader.Close()
		if err != nil {
			util.Errorln(util.CliTagError(err))
		}
	}()
	z.setZReader(reader)
	return z.unZip()
}

func (z *updateZip) setZReader(zr *zip.ReadCloser) {
	z.readers.zReader = zr
}

func (z *updateZip) unZip() error {
	var err error
	var writtenSize int64
	var tgPath string
	// 解压文件的数量限制(最大为1024)，防止内存耗尽
	if len(z.readers.zReader.File) > tooManyFiles {
		return util.CliTagError(util.GetMessage(util.MSG_UPDATE_COMPRESSED_PKG_TOO_MANY_FILES_ERROR))
	}
	for _, readerFile := range z.readers.zReader.File {
		// 检查累计文件大小
		if z.totalSize > tooBigTotalSize {
			return util.CliTagError(util.GetMessage(util.MSG_UPDATE_COMPRESSED_PKG_TOO_BIG_ERROR))
		}
		// 拒绝 zip 包中的符号链接条目
		if err = rejectSymlinkEntry(readerFile.Name, readerFile.FileInfo().Mode()); err != nil {
			return err
		}
		// 如果是.doc结尾的开源软件使用声明 或者是.md结尾的用户使用说明则解压到 命令行安装目录
		if strings.HasSuffix(readerFile.Name, ".doc") || strings.HasSuffix(readerFile.Name, ".md") {
			// 检查输出到目标路径
			tgPath = filepath.Join(z.mdPath, readerFile.Name)
			if !validateExtractPath(z.mdPath, tgPath) {
				return util.CliTagError(util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
			}
			writtenSize, err = copyZipFile(readerFile, tgPath, 0600)
			if err != nil {
				util.Warnln(err.Error())
				continue
			}
		} else {
			writtenSize, err = copyZipCli(readerFile, z.cliPath, z.fileMode)
			if err != nil {
				return err
			}
		}
		z.totalSize += writtenSize
	}
	return nil
}

// 升级前校验。确认安装包对应的 SHA256 是否合规。
func checkUpdateShaValue(ctx context.Context, body []byte, checksumURL, fileName string) error {
	util.CLIDebug(fmt.Sprintf("Checking %s integrity…", util.CliFullName))
	shaBody, err := SendRequestToRemoteRepo(ctx, checksumURL, model.JsonContentType)
	if err != nil {
		return util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_UPDATE_GET_SHA_VALUE_ERROR, err.Error()))
	}
	shaValue, err := expectedReleaseSHA256(shaBody, fileName)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_GET_SHA_VALUE_ERROR, err.Error()))
	}

	calValue, err := calShaValueWithProgress(body)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_GET_SHA_VALUE_ERROR, err.Error()))
	}

	if !strings.EqualFold(calValue, shaValue) {
		return util.CliTagError(util.GetMessage(util.MSG_CHECK_INTEGRITY_VALUE_TIPS))
	}

	return nil
}

func expectedReleaseSHA256(body []byte, fileName string) (string, error) {
	text := strings.ReplaceAll(string(body), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		if releaseSHA256Pattern.MatchString(sum) && name == fileName {
			return sum, nil
		}
	}
	return "", errors.New("checksum file does not contain a SHA256 for " + fileName)
}

func parseReleaseVersion(tag string) string {
	return strings.TrimPrefix(tag, "v")
}

func getUpdateFileName(tag string) (string, string, string) {
	systemType, fileType, contentType := GetDownloadParam()
	version := parseReleaseVersion(tag)
	if util.IsBetaEnvironment() {
		return fmt.Sprintf("%s-%s-%s-%s-beta.%s", util.CliName, version, systemType, runtime.GOARCH, fileType), fileType, contentType
	} else if util.IsGammaEnvironment() {
		return fmt.Sprintf("%s-%s-%s-%s-gamma.%s", util.CliName, version, systemType, runtime.GOARCH, fileType), fileType, contentType
	}
	return fmt.Sprintf("%s-%s-%s-%s.%s", util.CliName, version, systemType, runtime.GOARCH, fileType), fileType, contentType
}

var (
	downloadProgressOut io.Writer = os.Stdout
	progressLineWidth   int
)

type progressReader struct {
	reader io.Reader
	total  int64
	read   int64
	nextAt time.Time
}

func (p *progressReader) Read(buf []byte) (int, error) {
	n, err := p.reader.Read(buf)
	if n > 0 {
		p.read += int64(n)
		now := time.Now()
		if !now.Before(p.nextAt) {
			printDownloadProgress(p.read, p.total, false)
			p.nextAt = now.Add(time.Second)
		}
	}
	return n, err
}

func downloadReleasePackage(ctx context.Context, url, contentType string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, util.GetMethod, url, nil)
	if err != nil {
		return nil, util.CliTagError(err)
	}
	request.URL.Scheme = model.HttpsScheme
	request.Header.Add(util.HeaderContentType, contentType)
	response, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, util.OpenApiTagError(err)
	}
	if response == nil || !util.IsSuccess(response.StatusCode) {
		_, bodyErr := util.GetResponseBody(response, true)
		if bodyErr != nil {
			return nil, util.OpenApiTagError(bodyErr)
		}
		return nil, util.OpenApiTagError(errors.New(util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR)))
	}
	body, err := readBodyWithProgress(response)
	if err != nil {
		return nil, util.OpenApiTagError(err)
	}
	return body, nil
}

func readBodyWithProgress(response *http.Response) ([]byte, error) {
	if response.Body == nil {
		return nil, errors.New(util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
	}
	defer response.Body.Close()
	reader := &progressReader{reader: response.Body, total: response.ContentLength, nextAt: time.Now()}
	body, err := io.ReadAll(reader)
	printDownloadProgress(int64(len(body)), response.ContentLength, true)
	if err != nil {
		return nil, errors.New(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_BODY_ERROR, err.Error()))
	}
	if len(body) == 0 {
		return nil, errors.New(util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
	}
	return body, nil
}

func calShaValueWithProgress(body []byte) (string, error) {
	hash := sha256.New()
	total := int64(len(body))
	const chunk int64 = 256 * 1024
	nextAt := time.Now()
	var read int64
	for offset := int64(0); offset < total || (total == 0 && read == 0); offset += chunk {
		end := offset + chunk
		if end > total {
			end = total
		}
		if _, err := hash.Write(body[offset:end]); err != nil {
			return "", err
		}
		read = end
		now := time.Now()
		done := read == total
		if done || !now.Before(nextAt) {
			printCheckProgress(read, total, done)
			nextAt = now.Add(200 * time.Millisecond)
		}
		if total == 0 {
			break
		}
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func printCheckProgress(read, total int64, done bool) {
	var line string
	if total > 0 {
		percent := read * 100 / total
		if percent > 100 {
			percent = 100
		}
		line = util.GetMessageWithThreeParam(util.MSG_UPDATE_CHECK_PROGRESS, fmt.Sprintf("%d", percent), formatByteSize(read), formatByteSize(total))
	} else {
		line = util.GetMessageWithOneParam(util.MSG_UPDATE_CHECK_PROGRESS_UNKNOWN, formatByteSize(read))
	}
	writeProgressLine(line, done)
}

func printDownloadProgress(read, total int64, done bool) {
	var line string
	if total > 0 {
		percent := read * 100 / total
		if percent > 100 {
			percent = 100
		}
		line = util.GetMessageWithThreeParam(util.MSG_UPDATE_DOWNLOAD_PROGRESS, fmt.Sprintf("%d", percent), formatByteSize(read), formatByteSize(total))
	} else {
		line = util.GetMessageWithOneParam(util.MSG_UPDATE_DOWNLOAD_PROGRESS_UNKNOWN, formatByteSize(read))
	}
	writeProgressLine(line, done)
}

func writeProgressLine(line string, done bool) {
	width := displayWidth(line)
	pad := 0
	if width < progressLineWidth {
		pad = progressLineWidth - width
	} else {
		progressLineWidth = width
	}
	blank := strings.Repeat(" ", pad)
	if done {
		fmt.Fprintf(downloadProgressOut, "\r%s%s\n", line, blank)
		progressLineWidth = 0
		return
	}
	fmt.Fprintf(downloadProgressOut, "\r%s%s", line, blank)
}

func isWideRune(r rune) bool {
	return (r >= 0x1100 && r <= 0x115F) ||
		(r >= 0x2E80 && r <= 0xA4CF) ||
		(r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFE10 && r <= 0xFE19) ||
		(r >= 0xFE30 && r <= 0xFE6F) ||
		(r >= 0xFF00 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) ||
		(r >= 0x1F300 && r <= 0x1F64F) ||
		(r >= 0x1F900 && r <= 0x1F9FF) ||
		(r >= 0x20000 && r <= 0x3FFFD)
}

func displayWidth(s string) int {
	width := 0
	for _, r := range s {
		if isWideRune(r) {
			width += 2
			continue
		}
		width++
	}
	return width
}

func formatByteSize(n int64) string {
	if n < 0 {
		n = 0
	}
	const unit int64 = 1024
	if n < unit {
		return fmt.Sprintf("%dB", n)
	}
	div, exp := unit, 0
	for value := n / unit; value >= unit && exp < len("KMG")-1; value /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%cB", float64(n)/float64(div), "KMG"[exp])
}

// cli工具升级：校验sha256文件，替换为最新cli工具
func upgrade(tag string) error {
	if !releaseTagPattern.MatchString(tag) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, "invalid release tag"))
	}
	if err := checkReleaseArch(); err != nil {
		return err
	}
	fileName, fileType, contentType := getUpdateFileName(tag)
	assetURL := releaseAssetURL(tag, fileName)
	util.CLIDebug(fmt.Sprintf("Downloading new %s version…", util.CliFullName))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	var body []byte
	err := runWithReadTimeout(releaseDownloadTimeout, func() error {
		var reqErr error
		body, reqErr = downloadReleasePackage(ctx, assetURL, contentType)
		if reqErr != nil {
			return util.ResetErrorMessage(reqErr, util.GetMessageWithOneParam(util.MSG_UPDATE_DOWNLOAD_CLI_ERROR, reqErr.Error()))
		}
		return checkUpdateShaValue(ctx, body, assetURL+model.ShaSuffix, fileName)
	})
	if err != nil {
		return err
	}

	tempPath, err := WritePackageToTempPath(body, fileName)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error()))
	}
	if err = unZipCliPkg(fileType, tempPath); err != nil {
		err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error()))
	}
	moveFileToUserPath()
	// 删除压缩包
	RemoveTempCompressedPackage(tempPath)
	return err
}

// 解压cli更新包
func unZipCliPkg(fileType, tempPath string) error {
	upZip := &updateZip{mdPath: util.CliHome, cliPath: util.CliFileAbsPath, fileMode: getCliMode(util.CliFileAbsPath)}
	if fileType == "zip" {
		return unZipPkg(upZip, tempPath)
	} else if fileType == "tar.gz" {
		return unTarGzPkg(upZip, tempPath)
	} else {
		return errors.New(util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR))
	}
}

// CLOUD IDE场景下移动除cli二进制工具之外的文件到用户目录下
func moveFileToUserPath() {
	homePath, _ := util.GetHomePath()
	if !util.IsWindows() && util.CheckCloudShell() && util.CliHome == filepath.Join(homePath, "bin") {
		renameErr := os.Rename(filepath.Join(util.CliHome, "README.md"), filepath.Join(homePath, "README.md"))
		if renameErr != nil {
			util.CLIDebug("Failed to move README file to the user path.")
		}
		renameErr = os.Rename(filepath.Join(util.CliHome, "OpenSourceSoftwareNotice.md"), filepath.Join(homePath, "OpenSourceSoftwareNotice.md"))
		if renameErr != nil {
			util.CLIDebug("Failed to move OpenSourceSoftwareNotice file to the user path.")
		}
	}
}

// 交互式判断是否需要升级
func isNeedUpdate() bool {
	util.ConfirmationWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_UPDATE_STATEMENT, util.CliFullName))
	inputStr, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error())))
		return false
	}

	if inputStr {
		return true
	}

	util.Infoln(util.GetMessage(util.MSG_UPDATE_CANCELED_TIPS))
	return false
}

// UpdateCli 工具版本更新
func UpdateCli(ctx *model.Context) {
	if ctx.Command == nil {
		return
	}
	util.CLIDebug("ReleaseUrl is " + githubRepoBase().String() + "/releases/latest")
	util.CLIDebug("CliHome is " + util.CliHome)
	util.CLIDebug("CliFilePath is " + util.CliFileAbsPath)
	if checkUpdateCmdParam(ctx) {
		return
	}
	if err := checkReleaseArch(); err != nil {
		util.Errorln(err)
		return
	}
	// 只解析一次最新标签，版本比较和下载使用同一个标签。
	tag, err := GetLatestVersion()
	if err != nil {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error())))
		return
	}
	util.CLIDebug(fmt.Sprintf("Current version: %v, Latest version: %v", util.CliVersion, parseReleaseVersion(tag)))
	if !util.IsVersionNewer(util.CliVersion, tag) {
		util.CliLogInfoAndInfoln(util.GetMessageWithOneParam(util.MSG_THE_LATEST_VERSION_TIPS, util.CliVersion))
		return
	}

	if !util.IsMutual && !isNeedUpdate() {
		return
	}
	util.IsMutual = false

	if err = upgrade(tag); err != nil {
		util.Errorln(err)
		util.Infoln(fmt.Sprintf("\n%s", util.GetMessageWithOneParam(util.MSG_DOWNLOAD_LATEST_PKG_IN_WEB_TIPS, releaseRepoRawURL+"/releases")))
		return
	}
	util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_UPDATE_SUCCESS))
	util.CliLogInfoAndInfoln(util.GetMessageWithTwoParam(util.MSG_THE_CURRENT_VERSION_TIPS, util.CliFullName, parseReleaseVersion(tag)))
	if util.InteractiveMode {
		util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_UPGRADE_SUCCESS_IN_INTERACTIVE_MODE_TIPS))
	}
}

func GetLatestVersion() (string, error) {
	util.CLIDebug(fmt.Sprintf("Checking current %s version…", util.CliFullName))
	tag, err := resolveLatestReleaseTag()
	if err != nil {
		return util.NullString, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_UPDATE_GET_NEW_VERSION_ERROR, err.Error()))
	}
	return tag, nil
}

func unsupportedReleaseArch(goos, goarch string) bool {
	return goos == "windows" && goarch != "amd64"
}

func checkReleaseArch() error {
	goos, goarch := currentReleaseOS()
	if unsupportedReleaseArch(goos, goarch) {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_ARCH_UNSUPPORTED_ERROR, goarch))
	}
	return nil
}

func releaseAssetURL(tag, fileName string) string {
	asset := githubRepoBase()
	asset.Path = strings.TrimRight(asset.Path, "/") + "/releases/download/" + tag + "/" + fileName
	return asset.String()
}

func cleanReleasePath(target *url.URL) (string, error) {
	if target == nil {
		return "", errors.New("unexpected release redirect")
	}
	raw := target.Path
	if strings.Contains(raw, "\\") || strings.Contains(raw, "//") || strings.Contains(target.EscapedPath(), "//") {
		return "", errors.New("unexpected release redirect")
	}
	for _, part := range strings.Split(raw, "/") {
		if part == "." || part == ".." {
			return "", errors.New("unexpected release redirect")
		}
	}
	return strings.TrimRight(raw, "/"), nil
}

func allowReleaseRedirect(target *url.URL) error {
	path, err := cleanReleasePath(target)
	if err != nil {
		return err
	}
	base := githubRepoBase()
	if target.User != nil || !strings.EqualFold(target.Scheme, base.Scheme) || target.Port() != base.Port() || !strings.EqualFold(target.Hostname(), base.Hostname()) {
		return errors.New("unexpected release redirect")
	}
	basePath := strings.TrimRight(githubRepoBase().Path, "/")
	if path != basePath && !strings.HasPrefix(path, basePath+"/") {
		return errors.New("unexpected release redirect")
	}
	return nil
}

func releaseTagFromURL(target *url.URL) (string, error) {
	if target == nil || target.RawQuery != "" || target.Fragment != "" {
		return "", errors.New("invalid latest release tag")
	}
	if err := allowReleaseRedirect(target); err != nil {
		return "", errors.New("invalid latest release tag")
	}
	path, err := cleanReleasePath(target)
	if err != nil {
		return "", errors.New("invalid latest release tag")
	}
	prefix := strings.TrimRight(githubRepoBase().Path, "/") + "/releases/tag/"
	if !strings.HasPrefix(path, prefix) {
		return "", errors.New("invalid latest release tag")
	}
	tag := strings.TrimPrefix(path, prefix)
	if strings.Contains(tag, "/") || !releaseTagPattern.MatchString(tag) {
		return "", errors.New("invalid latest release tag")
	}
	return tag, nil
}

func resolveLatestReleaseTag() (string, error) {
	latest := githubRepoBase()
	latest.Path = strings.TrimRight(latest.Path, "/") + "/releases/latest"
	request, err := http.NewRequest(http.MethodGet, latest.String(), nil)
	if err != nil {
		return "", err
	}
	request.Header.Set(model.HeaderUserAgent, util.GetUserAgentValue())
	readTimeout := config.TimeoutMap[config.ReadTimeoutOldParam]
	connectTimeout := config.TimeoutMap[config.ConnectTimeoutOldParam]
	client, err := model.BuildHttpClient(readTimeout, connectTimeout)
	if err != nil {
		return "", err
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return allowReleaseRedirect(req.URL)
	}
	response, err := client.Do(request)
	if response != nil && response.Body != nil {
		response.Body.Close()
	}
	if err != nil {
		return "", err
	}
	if response == nil {
		return "", errors.New("invalid latest release tag")
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return "", errors.New(response.Status)
	}
	if response.Request == nil {
		return "", errors.New("invalid latest release tag")
	}
	return releaseTagFromURL(response.Request.URL)
}

func checkUpdateCmdParam(ctx *model.Context) bool {
	if ctx.Command.GetHelp() {
		updateOperationHelp(ctx.Write)
		return true
	}
	if ctx.Command.Operation != util.NullString {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, ctx.Command.Operation)))
		updateOperationHelp(ctx.Write)
		return true
	}
	if err := getParamMapAndCheck(ctx); err != nil {
		util.Errorln(err)
		updateOperationHelp(ctx.Write)
		return true
	}
	return false
}
