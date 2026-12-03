// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestMain(m *testing.M) {
	DepositoryUrl = os.Getenv("Depository")
	CliToolUrl = DepositoryUrl + "/releases/download/"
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
		t.Skip("skip: requires Depository env (GitHub repo URL for CLI releases)")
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
	version, err := GetLatestVersion()
	if err != nil {
		return util.NullString, err
	}
	fileName, originFileType, contentType := getUpdateFileName(version)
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
	downloadUrl := CliToolUrl + "v" + version + "/" + fileName
	body, err := SendRequestToRemoteRepo(downloadUrl, contentType)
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
		t.Skip("skip: requires Depository env (GitHub repo URL for CLI releases)")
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
	packageName, fileType, contentType := getUpdateFileName("0.0.1")
	if !util.IsWindows() {
		assert.Equal(t, "huaweicloud-cli-0.0.1-linux-amd64.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "huaweicloud-cli-0.0.1-windows-amd64.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}
	util.Environment = "beta"
}

func TestGetUpdateFileNameForEnvironment(t *testing.T) {
	util.Environment = "gamma"
	packageName, fileType, contentType := getUpdateFileName("0.0.1")
	if !util.IsWindows() {
		assert.Equal(t, "huaweicloud-cli-0.0.1-linux-amd64-gamma.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "huaweicloud-cli-0.0.1-windows-amd64-gamma.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}

	util.Environment = "beta"
	packageName, fileType, contentType = getUpdateFileName("0.0.1")
	if !util.IsWindows() {
		assert.Equal(t, "huaweicloud-cli-0.0.1-linux-amd64-beta.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "huaweicloud-cli-0.0.1-windows-amd64-beta.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}
}

func TestUpgrade(t *testing.T) {
	if os.Getenv("Depository") == "" {
		t.Skip("skip: requires Depository env (GitHub repo URL for CLI releases)")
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
	err = upgrade()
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
	err := checkUpdateShaValue([]byte("test"), "test")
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

func TestGetLatestVersion_InvalidUrl(t *testing.T) {
	originalUrl := DepositoryUrl
	DepositoryUrl = "https://invalid.test.example.com.nonexistent/repo"
	defer func() { DepositoryUrl = originalUrl }()
	version, err := GetLatestVersion()
	assert.NotNil(t, err)
	assert.Equal(t, util.NullString, version)
}

func TestIsLatestVersion_InvalidUrl(t *testing.T) {
	originalUrl := DepositoryUrl
	DepositoryUrl = "https://invalid.test.example.com.nonexistent/repo"
	defer func() { DepositoryUrl = originalUrl }()
	isLatest, err := isLatestVersion()
	assert.NotNil(t, err)
	assert.False(t, isLatest)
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
	originalUrl := DepositoryUrl
	DepositoryUrl = "https://invalid.test.example.com.nonexistent/repo"
	defer func() { DepositoryUrl = originalUrl }()

	err := upgrade()
	assert.NotNil(t, err)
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
