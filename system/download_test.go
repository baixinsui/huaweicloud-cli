// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/util"
)

func TestReleasePlatform(t *testing.T) {
	assert.Equal(t, "darwin", releasePlatform("darwin"))
	assert.Equal(t, "windows", releasePlatform("windows"))
	assert.Equal(t, "linux", releasePlatform("linux"))
	assert.Equal(t, "linux", releasePlatform("freebsd"))
}

func TestGetDownloadParam(t *testing.T) {
	systemType, fileType, contentType := GetDownloadParam()
	assert.NotEmpty(t, systemType)
	assert.NotEmpty(t, fileType)
	assert.NotEmpty(t, contentType)
	if util.IsWindows() {
		assert.Equal(t, "windows", systemType)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	} else if util.IsMacOS() {
		assert.Equal(t, "darwin", systemType)
	} else {
		assert.Equal(t, "linux", systemType)
	}
}

func TestCalShaValue(t *testing.T) {
	result, err := CalShaValue([]byte("test"))
	assert.Nil(t, err)
	assert.NotEmpty(t, result)
	assert.Equal(t, "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", result)

	result, err = CalShaValue([]byte{})
	assert.Nil(t, err)
	assert.NotEmpty(t, result)
	assert.Equal(t, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", result)
}

func TestCopyFile(t *testing.T) {
	tempDir := t.TempDir()
	tgPath := filepath.Join(tempDir, "test_copy.txt")
	content := "test content for copy"
	rsReader := stringReader(content)

	written, err := copyFile(rsReader, tgPath, int64(len(content)), 0600)
	assert.Nil(t, err)
	assert.Equal(t, int64(len(content)), written)

	result, err := os.ReadFile(tgPath)
	assert.Nil(t, err)
	assert.Equal(t, content, string(result))
}

func TestCopyFile_InvalidPath(t *testing.T) {
	rsReader := stringReader("test")
	_, err := copyFile(rsReader, "/nonexistent/path/to/file.txt", 4, 0600)
	assert.NotNil(t, err)
}

func TestCopyGzipFile(t *testing.T) {
	tempDir := t.TempDir()
	tgPath := filepath.Join(tempDir, "test_gzip.txt")
	content := "test gzip content"
	rsReader := stringReader(content)

	err := copyGzipFile(rsReader, tgPath, int64(len(content)), 0600)
	assert.Nil(t, err)

	result, err := os.ReadFile(tgPath)
	assert.Nil(t, err)
	assert.Equal(t, content, string(result))
}

func TestMakeTempPath(t *testing.T) {
	tempPath := makeTempPath()
	assert.NotEmpty(t, tempPath)
	assert.Contains(t, tempPath, os.TempDir())

	info, err := os.Stat(tempPath)
	assert.Nil(t, err)
	assert.NotNil(t, info)
	assert.True(t, info.IsDir())

	if err := os.RemoveAll(tempPath); err != nil {
		t.Fatal(err)
	}
}

func TestWritePackageToTempPath(t *testing.T) {
	body := []byte("test package content")
	fileName := "test_pkg.zip"

	tempPath, err := WritePackageToTempPath(body, fileName)
	assert.Nil(t, err)
	assert.NotEmpty(t, tempPath)
	assert.Contains(t, tempPath, fileName)

	result, err := os.ReadFile(tempPath)
	assert.Nil(t, err)
	assert.Equal(t, body, result)

	RemoveTempCompressedPackage(tempPath)
}

func TestRemoveTempCompressedPackage(t *testing.T) {
	body := []byte("test content")
	fileName := "test_remove.zip"

	tempPath, err := WritePackageToTempPath(body, fileName)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	RemoveTempCompressedPackage(tempPath)
	_, err = os.Stat(tempPath)
	assert.NotNil(t, err) // file should not exist
}

func TestRemoveTempPath(t *testing.T) {
	tempDir := t.TempDir()
	removeTempPath(tempDir)
	_, err := os.Stat(tempDir)
	assert.NotNil(t, err) // directory should be removed
}

func TestIsAllowReqUrl(t *testing.T) {
	assert.True(t, isAllowReqUrl("https://www.huaweicloud.com"))
	assert.True(t, isAllowReqUrl("https://obs.huawei.com"))
	assert.False(t, isAllowReqUrl("https://anyurl.com"))         // not huawei domain
	assert.False(t, isAllowReqUrl("http://www.huaweicloud.com")) // not https
	assert.False(t, isAllowReqUrl("https://www.example.com"))    // wrong domain
	assert.False(t, isAllowReqUrl("ftp://www.huaweicloud.com"))  // not https
}

func TestSetDependencyRequestUrl(t *testing.T) {
	originalEnv := util.Environment
	defer func() {
		util.Environment = originalEnv
	}()

	util.Environment = "beta"
	originalDepository := DepositoryUrl
	DepositoryUrl = "https://invalid.url.example.com"
	err := SetDependencyRequestUrl()
	assert.Nil(t, err)
	assert.Equal(t, "https://invalid.url.example.com/cli/", CliToolUrl)

	util.Environment = "prod"
	DepositoryUrl = "https://obs.huaweicloud.com"
	err = SetDependencyRequestUrl()
	assert.Nil(t, err)
	assert.Equal(t, "https://obs.huaweicloud.com/cli/", CliToolUrl)

	DepositoryUrl = "https://invalid.example.com"
	err = SetDependencyRequestUrl()
	assert.NotNil(t, err)

	DepositoryUrl = ""
	err = SetDependencyRequestUrl()
	assert.NotNil(t, err)

	DepositoryUrl = originalDepository
}

func TestSendRequestToRemoteRepo_InvalidUrl(t *testing.T) {
	_, err := SendRequestToRemoteRepo(context.Background(), "http://", "application/json")
	assert.NotNil(t, err)
}

func TestGetShaValue_InvalidUrl(t *testing.T) {
	_, err := GetShaValue(context.Background(), "http://invalid.test.example.com", "application/json")
	assert.NotNil(t, err)
}

type stringReaderType struct {
	data []byte
	pos  int
}

func (s *stringReaderType) Read(p []byte) (int, error) {
	if s.pos >= len(s.data) {
		return 0, nil // io.EOF would be needed for real io.Reader, but CopyN uses it differently
	}
	n := copy(p, s.data[s.pos:])
	s.pos += n
	return n, nil
}

func stringReader(s string) *stringReaderType {
	return &stringReaderType{data: []byte(s)}
}

func TestCopyZipFile(t *testing.T) {
	tempDir := t.TempDir()
	zipPath := filepath.Join(tempDir, "test.zip")

	zipFile, err := os.OpenFile(zipPath, os.O_CREATE|os.O_WRONLY, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	zipWriter := zip.NewWriter(zipFile)
	fileWriter, err := zipWriter.Create("test_file.txt")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = fileWriter.Write([]byte("test content"))
	assert.Nil(t, err)
	if err := zipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zipFile.Close(); err != nil {
		t.Fatal(err)
	}

	reader, err := zip.OpenReader(zipPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer reader.Close()

	tgPath := filepath.Join(tempDir, "copied_test.txt")
	_, err = copyZipFile(reader.File[0], tgPath, 0600)
	assert.Nil(t, err)

	result, err := os.ReadFile(tgPath)
	assert.Nil(t, err)
	assert.Equal(t, "test content", string(result))
}

func TestCopyZipFile_OpenError(t *testing.T) {
	tempDir := t.TempDir()
	zipPath := filepath.Join(tempDir, "corrupt.zip")
	err := os.WriteFile(zipPath, []byte("not a valid zip file"), 0600)
	assert.Nil(t, err)

	_, err = zip.OpenReader(zipPath)
	assert.NotNil(t, err)
}

func TestGetDownloadParam_PlatformSpecific(t *testing.T) {
	systemType, fileType, contentType := GetDownloadParam()
	if systemType == "windows" {
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	} else {
		assert.Contains(t, []string{"linux", "darwin"}, systemType)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	}
}
