// Package util
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"container/list"
	"reflect"

	"github.com/sirupsen/logrus"
)

// Column 表格一列显示数据的属性
type Column struct {
	Name    string    `yaml:"column"`
	Label   string    `yaml:"label"`
	ColPath string    `yaml:"colPath"`
	Align   AlignMode `yaml:"align"`
	Width   int       `yaml:"width"`
	Max     int       `yaml:"max"`
}

type OutputInfo struct {
	OutputFormat     string
	JsonFilterKey    string
	TableRowsKey     string
	TableColsKey     string
	TableNumKey      string
	Fields           []string // 表格化输出指定的字段
	FilterExpression string   // 表格化输出指定的层级
	QueryOutput      *Output  // table/json/tsv输出相关的信息
}

type Output struct {
	Format    string
	Query     string
	RowNumber string
}

type RowDefinition struct {
	cols   *list.List     // 表格的列属性
	value  interface{}    // 待打印的数据
	num    int            // 行值
	colLen map[string]int // 各列的列宽
}

type ColDefinition struct {
	cols  *list.List  // 表格的列属性
	value interface{} // 待打印的数据
	count int         // 总行数
	path  string      // 待打印的层级
}

var (
	MsgLang             = GetOsLang()
	Environment         = betaEnv
	PrivacyStatementUrl = "https://www.huaweicloud.com/declaration/sa_prp.html"
	SupportBaseUrl      = "https://support.huaweicloud.com"
	RequestHeaderLang   = RequestHeaderCn
	CliShortName        = "hcloud"
	CliName             = "huaweicloud-cli"
	CliFullNameCn       = "华为云命令行工具"
	CliFullNameEn       = "Huawei Cloud CLI"
	CliFullName         = CliFullNameCn // CLI的官方全称，根据语言动态设置，初始值为中文全称
	CliVersion          = "0.0.1-dev"
	CliLogFileSuffix    = ".log"
	IsMutual            = false // 是否是无交互模式
)

type AlignMode int

const (
	alignLeft AlignMode = iota
	AlignCentre
	alignRight
)

const (
	TrueStr             = "true"
	FalseStr            = "false"
	TableNum            = "No."
	EqualSign           = "="
	ParamPrefix         = "--"
	AnonymousString     = "****"
	Asterisk            = "*"
	ParamArray          = "[N]"
	ParamObject         = "{*}"
	Separator           = "."
	NewlineSeparator    = "\n"
	Comma               = ","
	Colon               = ":"
	AtSign              = "@"
	Semicolon           = ";"
	RefSeparator        = "/"
	ParamOnePrefix      = "-"
	ParamTypeNonFlag    = "!"
	Underscore          = "_"
	QuestionMark        = "?"
	NullString          = ""
	OneSpaceStr         = " "
	SpaceStr            = "  "
	FourSpaceStr        = "    "
	Tabs                = "\t"
	VerticalLine        = "|"
	LeftBracket         = "["
	RightBracket        = "]"
	ParamYes            = "-y"
	MaxUploadFileSize   = int64(5 << 22) // 20MB
	MaxMetadataFileSize = int64(5 << 20) // 5MB
	maxInputCommandLen  = int(1 << 14)   // 16KB
	LangCn              = "cn"
	LangEn              = "en"
	CliOld              = ".%s.old"
	RawFormat           = "raw"
	TableFormat         = "table"
	TsvFormat           = "tsv"
	JsonFormat          = "json"
	Help                = "help"
	Version             = "version"
	DryRun              = "dryrun"
	Debug               = "debug"
	Skeleton            = "skeleton"
	CliQuery            = "cli-query"
	CliOutputNum        = "cli-output-num"
	HtmlContentType     = "text/html"
	xHtmlContentType    = "application/xhtml+xml"
	CopyrightOriginYear = "2026"
)

// 定义进行特殊处理的error信息
const (
	NoSpaceToWritStr = "no space left on device" // 写文件时，空间不足
	NoConnection     = "No connection"           // 发送请求时，未建立连接
	IoTimeout        = "i/o timeout"
)

// 进行处理的环境变量
const (
	specialEnvFlag = "STACK"
	CompLine       = "COMP_LINE"
	CompPoint      = "COMP_POINT"
)

const (
	HeaderContentType      = "Content-Type"
	HeaderHost             = "Host"
	HeaderAuth             = "Authorization"
	HeaderSecurityToken    = "X-Security-Token"
	HeaderContentSha256    = "X-Sdk-Content-Sha256"
	DerivedBasicDateFormat = "20060102T150405Z"
	BasicDateFormat        = "20060102150405"
	DerivationAlgorithm    = "V11-HMAC-SHA256"
	DerivedDateFormat      = "20060102"
	InfoLevel              = "info"
	WarningLevel           = "warning"
	ErrorLevel             = "error"
	CliLogConfigName       = "logConfig.json"
	cloudShellValue        = "cloudshell"
	hcloudToolkitValue     = "hcloud-toolkit"
	DefaultFileSizeValue   = 20
	DefaultFileNumValue    = 3
	singleRunePrintLen     = 1
	hanSingleRunePrintLen  = 2
	DotCom                 = ".com"
	dotCn                  = ".cn"
	SpaceUrlEncodeStr      = "%20"
	EmptyMap               = "{}"
	EmptyArray             = "[]"
)

const (
	Swag2CollectionFormatCSV   = "csv"
	Swag2CollectionFormatSSV   = "ssv"
	Swag2CollectionFormatTSV   = "tsv"
	Swag2CollectionFormatPipes = "pipes"
	Swag2CollectionFormatMulti = "multi"
	Swag3StyleSimple           = "simple"
	Swag3StyleLabel            = "label"
	Swag3StyleMatrix           = "matrix"
	Swag3StyleForm             = "form"
	Swag3StyleSpaceDelimited   = "spaceDelimited"
	Swag3StylePipeDelimited    = "pipeDelimited"
)

type responseError struct {
	codes    []string
	messages []string
}

var (
	levelMap = map[int]logrus.Level{
		4: logrus.InfoLevel,
		3: logrus.WarnLevel,
		2: logrus.ErrorLevel,
	}
	fileContentTypes    = []string{"application/zip", "application/octet-stream", "application/x-msdownload"}
	errorCodeSlice      = []string{"error_code", "Code", "errorCode", "errCode"}
	errorMessageSlice   = []string{"error_msg", "errMsg", "message", "errorMessage", "externalMessage", "error_message"}
	blackUploadFileExt  = []string{".asp", ".aspx", ".php", ".jsp", ".cer", ".asa", ".sh", ".exe"}
	twoCharsPunctuation = []rune{'，', '。', '、', '；', '：', '？', '！', '＠', '＃', '￥', '％', '＆', '（', '）', '《', '》',
		'〈', '〉', '【', '】', '『', '』', '〔', '〕', '「', '」', '～', '﹄', '﹃', '﹂', '﹁'}
	getLineColsAndValues = map[reflect.Kind]func(*OutputInfo, interface{}, int) (string, error){
		reflect.Map:     getMapKind,
		reflect.Array:   getArrayKind,
		reflect.Slice:   getArrayKind,
		reflect.String:  getBasicKind,
		reflect.Int:     getBasicKind,
		reflect.Int8:    getBasicKind,
		reflect.Int16:   getBasicKind,
		reflect.Int32:   getBasicKind,
		reflect.Int64:   getBasicKind,
		reflect.Bool:    getBasicKind,
		reflect.Float32: getBasicKind,
		reflect.Float64: getBasicKind,
		reflect.Uint8:   getBasicKind,
	}
)

type supportDocUsage int

const (
	HomeSupport supportDocUsage = iota
	DownloadSupport
	JsonInputSupport
	AuthSupport
)

const (
	GetMethod     = "GET"
	PostMethod    = "POST"
	PutMethod     = "PUT"
	PatchMethod   = "PATCH"
	DeleteMethod  = "DELETE"
	HeadMethod    = "HEAD"
	OptionsMethod = "OPTIONS"
	TraceMethod   = "TRACE"
)

const (
	HeaderXLanguage = "X-language"
	RequestHeaderCn = "zh-cn"
	RequestHeaderEn = "en-us"
)

type CliErrorType struct {
	errMessage string
	errTag     ErrTag
}

type ErrTag string

type CliLogger struct {
	MaxFileSize        int64        `json:"maxFileSize"`
	MaxFileNum         int          `json:"maxFileNum"`
	LogLevel           logrus.Level `json:"logLevel"`
	LogRetentionPeriod int          `json:"logRetentionPeriod"`
	Path               string       `json:"-"`
}
