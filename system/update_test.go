// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestMain(m *testing.M) {
	DepositoryUrl = os.Getenv("Depository")
	CliToolUrl = DepositoryUrl + "/cli/"
	codelabsDomain = os.Getenv("codelabsDomain")
	codelabsListCodeSamples = codelabsDomain + "/v1/code-samples?product_short=HCloud%20CLI,KooCLI"
	_ = common.SetCliNameAndDefaultPath()
	tempDir, err := os.MkdirTemp("", "hcloud-test-*")
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			fmt.Fprintf(os.Stderr, "cleanup temp dir failed: %v\n", err)
		}
	}()
	common.RootPath = tempDir
	common.ConfigPath = filepath.Join(tempDir, "config.json")
	_ = m.Run()
}

func TestGetFileMode(t *testing.T) {
	if util.IsWindows() {
		t.Skip("file mode semantics are platform-dependent; covered by Linux CI")
	}
	result := getCliMode(util.CliShortName + ".exe")
	assert.Equal(t, os.FileMode(0700), result)
}

func TestUpdateCli(t *testing.T) {
	if os.Getenv("Depository") == "" {
		t.Skip("skip: requires Depository env (CLI release OBS path)")
	}
	for _, fileType := range []string{"zip", "tar.gz"} {
		err := createOldCLIForTest(fileType)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		util.IsMutual = true
		write := new(bytes.Buffer)
		ctx, err := prepareContextTest(&config.Profile{})
		assert.Nil(t, err)
		if err != nil {
			return
		}
		ctx.Write = write
		UpdateCli(ctx)
		assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())
		assert.False(t, util.IsMutual)
		ctx.InputParams = common.InputParams{config.CliReadTimeout: &common.InputParam{Value: "5", HasParsed: true},
			config.CliConnectTimeout: &common.InputParam{Value: "6", HasParsed: true}}
		ctx.Command.Service = model.UpdateOperate
		UpdateCli(ctx)
		assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())
		util.RemovePath("OpenSourceSoftwareNotice.md", "README.md", util.CliFileAbsPath)
	}
}

func getZipOrTarGzForUpdateForTest(fileType string) (string, error) {
	tag, err := resolveLatestReleaseTag()
	if err != nil {
		return util.NullString, err
	}
	fileName, originFileType, contentType := getUpdateFileName(tag)
	if util.IsWindows() {
		if fileType == "tar.gz" {
			fileName = strings.ReplaceAll(fileName, "windows", "linux")
			fileName = strings.ReplaceAll(fileName, originFileType, fileType)
			contentType = "application/gzip"
		}
	} else if fileType == "zip" {
		fileName = strings.ReplaceAll(fileName, "linux", "windows")
		fileName = strings.ReplaceAll(fileName, originFileType, fileType)
		contentType = "application/zip"
	}
	downloadUrl := releaseAssetURL(tag, fileName)
	body, err := SendRequestToRemoteRepo(context.Background(), downloadUrl, contentType)
	if err != nil {
		return util.NullString, err
	}
	return WritePackageToTempPath(body, fileName)
}

func createOldCLIForTest(fileType string) error {
	cliName := util.CliShortName
	if fileType == "zip" {
		cliName = cliName + ".exe"
	}
	util.CliFileAbsPath = cliName
	return createFileForTest(cliName, "test")
}

func TestDecompressCli(t *testing.T) {
	if os.Getenv("Depository") == "" {
		t.Skip("skip: requires Depository env (CLI release OBS path)")
	}
	for _, fileType := range []string{"zip", "tar.gz", "test"} {
		err := createOldCLIForTest(fileType)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		tempPath, err := getZipOrTarGzForUpdateForTest(fileType)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = unZipCliPkg(fileType, tempPath)
		if fileType == "test" {
			util.EqualError(t, err, util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR))
		} else {
			assert.Nil(t, err)
		}
		RemoveTempCompressedPackage(tempPath)
		util.RemovePath("OpenSourceSoftwareNotice.md", "README.md", util.CliFileAbsPath)
	}
}

func TestCheckUpdateCmdParam(t *testing.T) {
	ctx := model.NewContext()
	ctx.Write = new(bytes.Buffer)
	ctx.Command.SetHelp(true)
	result := checkUpdateCmdParam(ctx)
	assert.True(t, result)

	ctx.Command.SetHelp(false)
	ctx.Command.Operation = config.SetOperation
	result = checkUpdateCmdParam(ctx)
	assert.True(t, result)

	ctx.Command.Service = model.UpdateOperate
	ctx.Command.Operation = util.NullString
	ctx.InputParams = common.InputParams{
		config.LangOldParam: &common.InputParam{Value: util.FalseStr, HasParsed: true},
	}
	result = checkUpdateCmdParam(ctx)
	assert.True(t, result)

	ctx.InputParams = common.InputParams{
		config.ReadTimeoutOldParam: &common.InputParam{Value: "5", HasParsed: true},
	}
	result = checkUpdateCmdParam(ctx)
	assert.False(t, result)
}

func TestGetUpdateFileNameForStation(t *testing.T) {
	util.Environment = "prod"
	packageName, fileType, contentType := getUpdateFileName("v1.2.3")
	if !util.IsWindows() {
		assert.Equal(t, "huaweicloud-cli-1.2.3-linux-amd64.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "huaweicloud-cli-1.2.3-windows-amd64.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}
	util.Environment = "beta"
}

func TestGetUpdateFileNameForEnvironment(t *testing.T) {
	util.Environment = "gamma"
	packageName, fileType, contentType := getUpdateFileName("v1.2.3")
	if !util.IsWindows() {
		assert.Equal(t, "huaweicloud-cli-1.2.3-linux-amd64-gamma.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "huaweicloud-cli-1.2.3-windows-amd64-gamma.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}

	util.Environment = "beta"
	packageName, fileType, contentType = getUpdateFileName("v1.2.3")
	if !util.IsWindows() {
		assert.Equal(t, "huaweicloud-cli-1.2.3-linux-amd64-beta.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "huaweicloud-cli-1.2.3-windows-amd64-beta.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}
}

func TestUpgrade(t *testing.T) {
	if os.Getenv("Depository") == "" {
		t.Skip("skip: requires Depository env (CLI release OBS path)")
	}
	fileType := "zip"
	if !util.IsWindows() {
		fileType = "tar.gz"
	}
	err := createOldCLIForTest(fileType)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	tag, err := resolveLatestReleaseTag()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = upgrade(tag)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.RemovePath("OpenSourceSoftwareNotice.md", "README.md", util.CliFileAbsPath)
}

func TestIsNeedUpdate(t *testing.T) {
	result := isNeedUpdate()
	assert.False(t, result)
}

func TestRenameCli(t *testing.T) {
	errMsg := "no such file or directory"
	if util.IsWindows() {
		errMsg = "The system cannot find the file specified."
	}
	err := renameCli("testTag", "testOld", "testNew")
	util.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR,
		"testTag", "testOld", "rename testTag testOld: "+errMsg))
	err = createFileForTest("testTag", "test1")
	assert.Nil(t, err)
	err = renameCli("testTag", "testOld", "testNew")
	util.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR,
		"testNew", "testTag", "rename testNew testTag: "+errMsg))
	util.RemovePath("testTag", "testOld", "testNew")
}

func TestCheckUpdateShaValue(t *testing.T) {
	err := checkUpdateShaValue(context.Background(), []byte("test"), "test", "pkg.tar.gz")
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_UPDATE_GET_SHA_VALUE_ERROR,
		"http: no Host in request URL")))
}

func TestUnZipCliPkg_InvalidFileType(t *testing.T) {
	err := unZipCliPkg("test", "nonexistent_path")
	assert.NotNil(t, err)
}

func TestUnZipCliPkg_ZipNonExistentFile(t *testing.T) {
	err := unZipCliPkg("zip", "nonexistent_file.zip")
	assert.NotNil(t, err)
}

func TestUnZipCliPkg_TarGzNonExistentFile(t *testing.T) {
	err := unZipCliPkg("tar.gz", "nonexistent_file.tar.gz")
	assert.NotNil(t, err)
}

func TestPrepareUpdateCliPath(t *testing.T) {
	tempDir := t.TempDir()
	tgPath := filepath.Join(tempDir, "hcloud")
	newCliPath, oldCliPath, err := prepareUpdateCliPath(tgPath)
	assert.Nil(t, err)
	assert.Contains(t, newCliPath, ".hcloud.new")
	assert.Contains(t, oldCliPath, ".hcloud.old")
}

func TestMoveFileToUserPath(t *testing.T) {
	moveFileToUserPath()
}

func TestReleaseTagFromURL(t *testing.T) {
	base := githubRepoBase()
	valid, err := url.Parse(base.String() + "/releases/tag/v1.0.0")
	assert.Nil(t, err)
	tag, err := releaseTagFromURL(valid)
	assert.Nil(t, err)
	assert.Equal(t, "v1.0.0", tag)

	valid.RawQuery = "draft=1"
	_, err = releaseTagFromURL(valid)
	assert.NotNil(t, err)

	extra, err := url.Parse(base.String() + "/releases/tag/v1.0.0/extra")
	assert.Nil(t, err)
	_, err = releaseTagFromURL(extra)
	assert.NotNil(t, err)

	other, err := url.Parse("https://example.com" + base.EscapedPath() + "/releases/tag/v1.0.0")
	assert.Nil(t, err)
	_, err = releaseTagFromURL(other)
	assert.NotNil(t, err)
	assert.NotNil(t, allowReleaseRedirect(other))

	plain, err := url.Parse(base.String() + "/releases/tag/1.0.0")
	assert.Nil(t, err)
	_, err = releaseTagFromURL(plain)
	assert.NotNil(t, err)
}

func TestExpectedReleaseSHA256(t *testing.T) {
	const sum = "999784947607de67ce935ddcd2323bb6a66a9d9f9ff25caa4f343fa5958b8fe9"
	got, err := expectedReleaseSHA256([]byte(sum+"  huaweicloud-cli-windows-amd64.zip\n"), "huaweicloud-cli-windows-amd64.zip")
	assert.Nil(t, err)
	assert.Equal(t, sum, got)

	got, err = expectedReleaseSHA256([]byte(strings.ToUpper(sum)+" *huaweicloud-cli-linux-amd64.tar.gz\r\n"), "huaweicloud-cli-linux-amd64.tar.gz")
	assert.Nil(t, err)
	assert.Equal(t, sum, got)

	_, err = expectedReleaseSHA256([]byte(sum+"  other.zip\n"), "huaweicloud-cli-windows-amd64.zip")
	assert.NotNil(t, err)
	_, err = expectedReleaseSHA256([]byte(sum+"\n"), "huaweicloud-cli-windows-amd64.zip")
	assert.NotNil(t, err)
}

func TestUnsupportedReleaseArch(t *testing.T) {
	assert.True(t, unsupportedReleaseArch("windows", "arm64"))
	assert.False(t, unsupportedReleaseArch("windows", "amd64"))
	assert.False(t, unsupportedReleaseArch("linux", "arm64"))
	assert.False(t, unsupportedReleaseArch("darwin", "amd64"))
}

func TestRenameCli_Success(t *testing.T) {
	tempDir := t.TempDir()
	tgPath := filepath.Join(tempDir, "target")
	oldPath := filepath.Join(tempDir, "old_target")
	newPath := filepath.Join(tempDir, ".target.new")

	err := os.WriteFile(tgPath, []byte("original"), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = os.WriteFile(newPath, []byte("new"), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	err = renameCli(tgPath, oldPath, newPath)
	assert.Nil(t, err)

	result, err := os.ReadFile(tgPath)
	assert.Nil(t, err)
	assert.Equal(t, "new", string(result))
}

func TestUnZipPkg_WithRealZip(t *testing.T) {
	tempDir := t.TempDir()

	cliName := "test_cli_binary"
	cliPath := filepath.Join(tempDir, cliName)
	err := os.WriteFile(cliPath, []byte("cli binary content"), 0700)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	originalCliHome := util.CliHome
	originalCliFileAbsPath := util.CliFileAbsPath
	defer func() {
		util.CliHome = originalCliHome
		util.CliFileAbsPath = originalCliFileAbsPath
	}()
	util.CliHome = tempDir
	util.CliFileAbsPath = cliPath

	zipPath := filepath.Join(tempDir, "test_pkg.zip")
	zipFile, err := os.OpenFile(zipPath, os.O_CREATE|os.O_WRONLY, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	zipWriter := zip.NewWriter(zipFile)

	cliWriter, err := zipWriter.Create(cliName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = cliWriter.Write([]byte("new cli binary"))
	assert.Nil(t, err)

	mdWriter, err := zipWriter.Create("README.md")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = mdWriter.Write([]byte("README content"))
	assert.Nil(t, err)

	if err := zipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zipFile.Close(); err != nil {
		t.Fatal(err)
	}

	err = unZipCliPkg("zip", zipPath)
	assert.Nil(t, err)

	result, err := os.ReadFile(cliPath)
	assert.Nil(t, err)
	assert.Equal(t, "new cli binary", string(result))

	readmePath := filepath.Join(tempDir, "README.md")
	_, err = os.Stat(readmePath)
	assert.Nil(t, err)

	if err := os.Remove(readmePath); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(tempDir, ".test_cli_binary.old")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestUnTarGzPkg_WithRealTarGz(t *testing.T) {
	tempDir := t.TempDir()

	cliName := "test_cli_binary"
	cliPath := filepath.Join(tempDir, cliName)
	err := os.WriteFile(cliPath, []byte("cli binary content"), 0700)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	originalCliHome := util.CliHome
	originalCliFileAbsPath := util.CliFileAbsPath
	defer func() {
		util.CliHome = originalCliHome
		util.CliFileAbsPath = originalCliFileAbsPath
	}()
	util.CliHome = tempDir
	util.CliFileAbsPath = cliPath

	tarGzPath := filepath.Join(tempDir, "test_pkg.tar.gz")
	f, err := os.OpenFile(tarGzPath, os.O_CREATE|os.O_WRONLY, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	gzWriter := gzip.NewWriter(f)
	tarWriter := tar.NewWriter(gzWriter)

	hdr := &tar.Header{
		Name: cliName,
		Mode: 0700,
		Size: int64(len("new cli binary")),
	}
	err = tarWriter.WriteHeader(hdr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = tarWriter.Write([]byte("new cli binary"))
	assert.Nil(t, err)

	hdr2 := &tar.Header{
		Name: "README.md",
		Mode: 0600,
		Size: int64(len("README content")),
	}
	err = tarWriter.WriteHeader(hdr2)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = tarWriter.Write([]byte("README content"))
	assert.Nil(t, err)

	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	err = unZipCliPkg("tar.gz", tarGzPath)
	assert.Nil(t, err)

	result, err := os.ReadFile(cliPath)
	assert.Nil(t, err)
	assert.Equal(t, "new cli binary", string(result))

	readmePath := filepath.Join(tempDir, "README.md")
	_, err = os.Stat(readmePath)
	assert.Nil(t, err)

	if err := os.Remove(readmePath); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(tempDir, ".test_cli_binary.old")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestCliUpgradeError(t *testing.T) {
	err := upgrade("not-a-tag")
	assert.NotNil(t, err)
}

func TestGithubRepoBaseRejectsInvalidURL(t *testing.T) {
	previous := releaseRepoRawURL
	t.Cleanup(func() { releaseRepoRawURL = previous })
	releaseRepoRawURL = "http://["
	assert.Panics(t, func() { githubRepoBase() })
}

func TestUpgradeRejectsUnsupportedArch(t *testing.T) {
	previous := currentReleaseOS
	currentReleaseOS = func() (string, string) { return "windows", "arm64" }
	t.Cleanup(func() { currentReleaseOS = previous })
	assert.NotNil(t, upgrade("v1.2.3"))
}

func useInsecureReleaseClient(t *testing.T) {
	t.Helper()
	t.Setenv("NO_PROXY", "*")
	t.Setenv("no_proxy", "*")
	previous := model.ClientSkipSecureVerify
	skip := &model.CliSkipSecureVerify{}
	skip.SetIsSkpSecureVerify(true)
	model.ClientSkipSecureVerify = skip
	t.Cleanup(func() { model.ClientSkipSecureVerify = previous })
}

func useReleaseServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	useInsecureReleaseClient(t)
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	previous := releaseRepoRawURL
	releaseRepoRawURL = server.URL + "/huaweicloud/huaweicloud-cli"
	t.Cleanup(func() { releaseRepoRawURL = previous })
}

func useProdReleaseNames(t *testing.T) {
	t.Helper()
	previous := util.Environment
	util.Environment = "prod"
	t.Cleanup(func() { util.Environment = previous })
}

func tarGzForUpdate(t *testing.T, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	body := []byte(content)
	hdr := &tar.Header{Name: util.CliShortName, Mode: 0755, Size: int64(len(body))}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func zipForUpdate(t *testing.T, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	body := []byte(content)
	w, err := zw.Create(util.CliShortName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func packageForUpdate(t *testing.T, content, fileType string) []byte {
	t.Helper()
	if fileType == "zip" {
		return zipForUpdate(t, content)
	}
	return tarGzForUpdate(t, content)
}

func stageInstalledCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cliPath := filepath.Join(dir, util.CliShortName)
	if err := os.WriteFile(cliPath, []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}
	previousCLI := util.CliFileAbsPath
	previousHome := util.CliHome
	util.CliFileAbsPath = cliPath
	util.CliHome = dir
	t.Cleanup(func() {
		util.CliFileAbsPath = previousCLI
		util.CliHome = previousHome
	})
	return cliPath
}

func TestCleanReleasePathRejectsUnsafeTargets(t *testing.T) {
	_, err := cleanReleasePath(nil)
	assert.NotNil(t, err)
	for _, raw := range []string{
		"https://github.com/huaweicloud/huaweicloud-cli/../evil",
		"https://github.com/huaweicloud/huaweicloud-cli/a//b",
		"https://user@github.com/huaweicloud/huaweicloud-cli/releases/tag/v1.0.0",
		"http://github.com/huaweicloud/huaweicloud-cli/releases/tag/v1.0.0",
		"https://github.com/other/repo/releases/tag/v1.0.0",
	} {
		parsed, parseErr := url.Parse(raw)
		assert.Nil(t, parseErr)
		assert.NotNil(t, allowReleaseRedirect(parsed), raw)
	}
	tagged, err := url.Parse(githubRepoBase().String() + "/releases/tag/v1.0.0")
	assert.Nil(t, err)
	tagged.Fragment = "note"
	_, err = releaseTagFromURL(tagged)
	assert.NotNil(t, err)
}

func TestResolveLatestReleaseTag(t *testing.T) {
	const tag = "v1.2.3"
	useReleaseServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases/latest"):
			http.Redirect(w, r, "/huaweicloud/huaweicloud-cli/releases/tag/"+tag, http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/releases/tag/"+tag):
			if _, err := w.Write([]byte("ok")); err != nil {
				util.CLIDebug(err.Error())
			}
		default:
			http.NotFound(w, r)
		}
	})
	got, err := resolveLatestReleaseTag()
	assert.Nil(t, err)
	assert.Equal(t, tag, got)
	version, err := GetLatestVersion()
	assert.Nil(t, err)
	assert.Equal(t, tag, version)
}

func TestResolveLatestReleaseTagRejectsBadResponses(t *testing.T) {
	useReleaseServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/status/") {
			w.WriteHeader(http.StatusNotFound)
			if _, err := w.Write([]byte("missing")); err != nil {
				util.CLIDebug(err.Error())
			}
			return
		}
		if strings.Contains(r.URL.Path, "/loop/") {
			http.Redirect(w, r, r.URL.Path, http.StatusFound)
			return
		}
		if strings.Contains(r.URL.Path, "/away/") {
			http.Redirect(w, r, "https://example.com/elsewhere", http.StatusFound)
			return
		}
		if _, err := w.Write([]byte("not a tag")); err != nil {
			util.CLIDebug(err.Error())
		}
	})
	base := releaseRepoRawURL
	releaseRepoRawURL = strings.Replace(base, "/huaweicloud/huaweicloud-cli", "/huaweicloud/huaweicloud-cli/status", 1)
	_, err := resolveLatestReleaseTag()
	assert.NotNil(t, err)

	releaseRepoRawURL = strings.Replace(base, "/huaweicloud/huaweicloud-cli", "/huaweicloud/huaweicloud-cli/loop", 1)
	_, err = resolveLatestReleaseTag()
	assert.NotNil(t, err)

	releaseRepoRawURL = strings.Replace(base, "/huaweicloud/huaweicloud-cli", "/huaweicloud/huaweicloud-cli/away", 1)
	_, err = resolveLatestReleaseTag()
	assert.NotNil(t, err)

	releaseRepoRawURL = base
	_, err = GetLatestVersion()
	assert.NotNil(t, err)
}

func TestCheckUpdateShaValueFromServer(t *testing.T) {
	useInsecureReleaseClient(t)
	fileName := "huaweicloud-cli-linux-amd64.tar.gz"
	payload := []byte("package-bytes")
	sum := sha256.Sum256(payload)
	sumText := hex.EncodeToString(sum[:])
	wrong := strings.Repeat("ab", 32)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/good":
			fmt.Fprintf(w, "%s  %s\n", sumText, fileName)
		case "/mismatch":
			fmt.Fprintf(w, "%s  %s\n", wrong, fileName)
		default:
			fmt.Fprintf(w, "%s  other.tar.gz\n", sumText)
		}
	}))
	t.Cleanup(server.Close)
	assert.Nil(t, checkUpdateShaValue(context.Background(), payload, server.URL+"/good", fileName))
	assert.NotNil(t, checkUpdateShaValue(context.Background(), payload, server.URL+"/mismatch", fileName))
	assert.NotNil(t, checkUpdateShaValue(context.Background(), payload, server.URL+"/other", fileName))
}

func TestUpgradeFromReleaseServer(t *testing.T) {
	useProdReleaseNames(t)
	cliPath := stageInstalledCLI(t)
	fileName, fileType, _ := getUpdateFileName("v1.2.3")
	payload := packageForUpdate(t, "new cli", fileType)
	sum := sha256.Sum256(payload)
	sumText := hex.EncodeToString(sum[:])
	useReleaseServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/"+fileName+".sha256"):
			fmt.Fprintf(w, "%s  %s\n", sumText, fileName)
		case strings.HasSuffix(r.URL.Path, "/"+fileName):
			if _, err := w.Write(payload); err != nil {
				util.CLIDebug(err.Error())
			}
		default:
			http.NotFound(w, r)
		}
	})
	assert.Nil(t, upgrade("v1.2.3"))
	installed, err := os.ReadFile(cliPath)
	assert.Nil(t, err)
	assert.Equal(t, "new cli", string(installed))

	useReleaseServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	assert.NotNil(t, upgrade("v1.2.3"))
}

func TestUpdateCliReleaseFlows(t *testing.T) {
	useProdReleaseNames(t)
	previousVersion := util.CliVersion
	previousMutual := util.IsMutual
	previousInteractive := util.InteractiveMode
	previousOS := currentReleaseOS
	t.Cleanup(func() {
		util.CliVersion = previousVersion
		util.IsMutual = previousMutual
		util.InteractiveMode = previousInteractive
		currentReleaseOS = previousOS
	})
	util.CliVersion = "0.1"
	util.IsMutual = true
	util.InteractiveMode = true

	currentReleaseOS = func() (string, string) { return "windows", "arm64" }
	ctx, err := prepareContextTest(&config.Profile{})
	assert.Nil(t, err)
	ctx.Command.Service = model.UpdateOperate
	ctx.InputParams = common.InputParams{
		config.ReadTimeoutOldParam: &common.InputParam{Value: "5", HasParsed: true},
	}
	UpdateCli(ctx)

	currentReleaseOS = previousOS
	ctx, err = prepareContextTest(&config.Profile{})
	assert.Nil(t, err)
	ctx.Command.Service = model.UpdateOperate
	ctx.InputParams = common.InputParams{
		config.ReadTimeoutOldParam: &common.InputParam{Value: "5", HasParsed: true},
	}
	useReleaseServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/releases/latest") {
			http.Redirect(w, r, "/huaweicloud/huaweicloud-cli/releases/tag/v0.0.1", http.StatusFound)
			return
		}
		if _, err := w.Write([]byte("ok")); err != nil {
			util.CLIDebug(err.Error())
		}
	})
	UpdateCli(ctx)

	fileName, fileType, _ := getUpdateFileName("v9.9.9")
	payload := packageForUpdate(t, "updated cli", fileType)
	sum := sha256.Sum256(payload)
	cliPath := stageInstalledCLI(t)
	useReleaseServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases/latest"):
			http.Redirect(w, r, "/huaweicloud/huaweicloud-cli/releases/tag/v9.9.9", http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/"+fileName+".sha256"):
			fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(sum[:]), fileName)
		case strings.HasSuffix(r.URL.Path, "/"+fileName):
			if _, err := w.Write(payload); err != nil {
				util.CLIDebug(err.Error())
			}
		default:
			if _, err := w.Write([]byte("ok")); err != nil {
				util.CLIDebug(err.Error())
			}
		}
	})
	ctx, err = prepareContextTest(&config.Profile{})
	assert.Nil(t, err)
	ctx.Command.Service = model.UpdateOperate
	ctx.InputParams = common.InputParams{
		config.ReadTimeoutOldParam: &common.InputParam{Value: "5", HasParsed: true},
	}
	UpdateCli(ctx)
	installed, err := os.ReadFile(cliPath)
	assert.Nil(t, err)
	assert.Equal(t, "updated cli", string(installed))

	useReleaseServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		if _, err := w.Write([]byte("missing")); err != nil {
			util.CLIDebug(err.Error())
		}
	})
	ctx, err = prepareContextTest(&config.Profile{})
	assert.Nil(t, err)
	ctx.Command.Service = model.UpdateOperate
	ctx.InputParams = common.InputParams{
		config.ReadTimeoutOldParam: &common.InputParam{Value: "5", HasParsed: true},
	}
	UpdateCli(ctx)
}

func TestDownloadProgressReportsBytes(t *testing.T) {
	previous := downloadProgressOut
	var output bytes.Buffer
	downloadProgressOut = &output
	t.Cleanup(func() { downloadProgressOut = previous })

	payload := bytes.Repeat([]byte("a"), 2048)
	response := &http.Response{
		StatusCode:    http.StatusOK,
		ContentLength: int64(len(payload)),
		Body:          io.NopCloser(bytes.NewReader(payload)),
	}
	body, err := readBodyWithProgress(response)
	assert.Nil(t, err)
	assert.Equal(t, payload, body)
	text := output.String()
	assert.Contains(t, text, "100%")
	assert.Contains(t, text, "2.0KB")
	assert.True(t, strings.HasSuffix(text, "\n"))
}

func TestCheckProgressReportsBytes(t *testing.T) {
	previous := downloadProgressOut
	var output bytes.Buffer
	downloadProgressOut = &output
	t.Cleanup(func() { downloadProgressOut = previous })

	payload := bytes.Repeat([]byte("a"), 2048)
	got, err := calShaValueWithProgress(payload)
	assert.Nil(t, err)
	expected, err := CalShaValue(payload)
	assert.Nil(t, err)
	assert.Equal(t, expected, got)
	text := output.String()
	assert.Contains(t, text, "100%")
	assert.Contains(t, text, "2.0KB")
	assert.True(t, strings.HasSuffix(text, "\n"))
}

func TestWriteProgressLineClearsShorterText(t *testing.T) {
	previous := downloadProgressOut
	previousWidth := progressLineWidth
	var output bytes.Buffer
	downloadProgressOut = &output
	progressLineWidth = 0
	t.Cleanup(func() {
		downloadProgressOut = previous
		progressLineWidth = previousWidth
	})

	longer := "Downloading upgrade package 9% (1023.9KB/23.5MB)"
	shorter := "Downloading upgrade package 10% (1.0MB/23.5MB)"
	writeProgressLine(longer, false)
	writeProgressLine(shorter, false)
	text := output.String()
	parts := strings.Split(text, "\r")
	assert.GreaterOrEqual(t, len(parts), 3)
	cleared := parts[len(parts)-1]
	assert.True(t, strings.HasPrefix(cleared, shorter))
	assert.GreaterOrEqual(t, displayWidth(cleared), displayWidth(longer))
	assert.Equal(t, displayWidth(longer), progressLineWidth)
}

func TestRunWithReadTimeoutRestoresPrevious(t *testing.T) {
	previousRead := config.TimeoutMap[config.ReadTimeoutOldParam]
	previousConnect := config.TimeoutMap[config.ConnectTimeoutOldParam]
	defer func() {
		config.TimeoutMap[config.ReadTimeoutOldParam] = previousRead
		config.TimeoutMap[config.ConnectTimeoutOldParam] = previousConnect
	}()
	config.TimeoutMap[config.ReadTimeoutOldParam] = 3 * time.Second
	config.TimeoutMap[config.ConnectTimeoutOldParam] = 4 * time.Second
	err := runWithReadTimeout(releaseDownloadTimeout, func() error {
		assert.Equal(t, releaseDownloadTimeout, config.TimeoutMap[config.ReadTimeoutOldParam])
		assert.Equal(t, releaseConnectTimeout, config.TimeoutMap[config.ConnectTimeoutOldParam])
		return assert.AnError
	})
	assert.Equal(t, assert.AnError, err)
	assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeoutOldParam])
	assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeoutOldParam])
}

func TestCliUpdateHelp(t *testing.T) {
	write := new(bytes.Buffer)
	ctx, err := prepareContextTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Write = write
	ctx.Command.Service = model.UpdateOperate
	ctx.Command.SetHelp(true)
	UpdateCli(ctx)
	assert.NotEqual(t, util.NullString, write.String())
}

func TestCliUpdateNilCmd(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command = nil
	UpdateCli(ctx)
}

func TestCliUpdateInvalidOp(t *testing.T) {
	write := new(bytes.Buffer)
	ctx, err := prepareContextTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Write = write
	ctx.Command.Service = model.UpdateOperate
	ctx.Command.Operation = "invalidOp"
	UpdateCli(ctx)
	assert.NotEqual(t, util.NullString, write.String())
}
