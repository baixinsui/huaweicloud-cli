<h1 align="center">华为云命令行工具</h1>

华为云命令行工具（简称`华为云CLI`）是华为云官方提供的命令行工具，支持 Linux、macOS 和 Windows 等多种操作系统。
它基于 Go 语言开发，支持 AK/SK、临时凭证、委托、SSO 等多种认证模式，具备智能补全、查询过滤、多格式输出、结果轮询等功能。

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square" alt="Go">
  <img src="https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-blue?style=flat-square" alt="Platform">
  <img src="https://img.shields.io/badge/arch-x86__64%20%7C%20ARM64-orange?style=flat-square" alt="Architecture">
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-green?style=flat-square" alt="License"></a>
</p>

> 本项目为华为云命令行工具服务 [KooCLI](https://support.huaweicloud.com/hcli/index.html) 的开源版本，支持除 OBS 服务操作外的全部功能；因配置文件格式不同，迁移时请参考[从 KooCLI 迁移配置](./docs/zh-cn/migration.md)。<br>
> 华为云CLI 通过调用云服务开放的 API 执行操作，使用前请确认账号已开通目标服务并具备相应权限。<br>
> 凭据以明文存储于本地配置文件，建议使用临时凭据（临时 AK/SK + Security Token），避免长期 AccessKey 带来的安全风险。

---

## 安装

**Linux / macOS：**

```bash
# 管理员用户执行
curl -fsSL https://raw.githubusercontent.com/huaweicloud/huaweicloud-cli/master/install.sh | bash
```

上述安装脚本如果执行成功会打印以下内容表示 华为云CLI 安装完成：

```bash
==> Resolving latest release
==> Installing Huawei Cloud CLI 1.0.0 (linux/amd64)
==> Downloading https://github.com/huaweicloud/huaweicloud-cli/releases/download/v1.0.0/huaweicloud-cli-1.0.0-linux-amd64.tar.gz
==> Downloading https://github.com/huaweicloud/huaweicloud-cli/releases/download/v1.0.0/huaweicloud-cli-1.0.0-linux-amd64.tar.gz.sha256
==> Verifying checksum
==> Extracting huaweicloud-cli-1.0.0-linux-amd64.tar.gz
==> sudo is required to write to /usr/local/bin
==> Installing hcloud to /usr/local/bin/hcloud
==> Replacing the existing hcloud executable
==> Successfully installed Huawei Cloud CLI 1.0.0 to /usr/local/bin/hcloud
```

**Windows：**

```powershell
# PowerShell 管理员模式下执行
irm https://raw.githubusercontent.com/huaweicloud/huaweicloud-cli/master/install.ps1 | iex
```

上述安装脚本如果执行成功会打印以下内容表示 华为云CLI 安装完成：

```bash
==> Resolving latest release
==> Installing Huawei Cloud CLI 1.0.0 (windows/amd64)
==> Downloading https://github.com/huaweicloud/huaweicloud-cli/releases/download/v1.0.0/huaweicloud-cli-1.0.0-windows-amd64.zip
==> Downloading https://github.com/huaweicloud/huaweicloud-cli/releases/download/v1.0.0/huaweicloud-cli-1.0.0-windows-amd64.zip.sha256
==> Verifying checksum
==> Extracting huaweicloud-cli-1.0.0-windows-amd64.zip
==> Installing hcloud.exe to C:\Users\Administrator\AppData\Local\hcloud\hcloud.exe
==> Replacing the existing hcloud.exe executable
==> Successfully installed Huawei Cloud CLI 1.0.0 to C:\Users\Administrator\AppData\Local\hcloud\hcloud.exe
==> Added C:\Users\Administrator\AppData\Local\hcloud to the User PATH.
```

> 以上所有安装脚本自动检测系统架构（x86_64 / aarch64），本地的安装路径分别是：<br>
> Linux/MacOS：`/usr/local/bin/`<br>
> Windows：`%LOCALAPPDATA%\hcloud\` (可用 HCLOUD_INSTALL_DIR 环境变量自定义路径）

**手动下载：** [官方下载页面](https://github.com/huaweicloud/huaweicloud-cli/releases)（提供各平台安装包）

**验证安装：**

安装完成后，执行以下命令查看版本信息以确认安装成功：

```bash
hcloud --version
Current Huawei Cloud CLI version: 1.0.0
```

**升级到最新版本：**

```bash
hcloud update
Huawei Cloud CLI will be upgraded to the latest version. Continue? (y/N): y
Downloading upgrade package 100% (23.5MB/23.5MB)
Checking upgrade package 100% (23.5MB/23.5MB)
Upgrade successful.
Current Huawei Cloud CLI version: 1.1.0
```

---

## 快速使用

### 步骤 1. 配置 Profile

使用 `hcloud configure init` 初始化 华为云CLI，按交互提示输入 AK/SK 和 Region，配置将保存至名为 `default` 的本地配置项中：

```bash
hcloud configure init
```

建议使用 `hcloud configure init` 进行初始配置，而非 `hcloud configure set`，避免将敏感信息暴露在终端、Agent对话历史中。
获取 AK/SK 请参考[创建访问密钥](https://support.huaweicloud.com/usermanual-hcli/hcli_09.html)。

> 首次运行 华为云CLI 时需确认同意[《华为云隐私政策声明》](https://www.huaweicloud.com/declaration/sa_prp.html)后方可继续使用，通过自动化或 Agent 使用配置 华为云CLI 时可使用 `--cli-agree-privacy-statement=true` 自动同意隐私协议。  

### 步骤 2. 调用 API

根据业务场景，传入对应参数发起调用：

```bash
hcloud ECS ListFlavors --cli-region=cn-north-4 --limit=20
```

### 步骤 3. 查看帮助

华为云CLI 提供了全局级别、服务级别、接口级别的帮助指令（`--help`），用于协助使用者在本地查询可用的服务、接口和参数：

全局级别帮助指令：可查看所有系统参数、可用云服务及其简称

```bash
hcloud --help
```

服务级别帮助指令：可查看某个服务支持的 API 列表及已支持该服务的区域列表（服务名不区分大小写）

```bash
hcloud ECS --help
hcloud ecs --help
```

接口级别帮助指令：可查看某个 API 支持的参数列表

```bash
hcloud ECS ListFlavors --help
```

> **命令语法速记**：`hcloud <服务简称> <操作名称> [--参数名=参数值 ...]`

---

## 常用能力

### Dry-run模式

通过 `--dryrun` 可在不发送实际请求的情况下，预览 CLI 构建的完整 HTTP 请求（Method、URI、Headers、Body），用于在调用前验证参数是否正确：

```bash
hcloud ECS ShowServer --server_id=<id> --dryrun
```

### 交互式模式

通过 `--interactive` 进入交互模式，CLI 将提供命令补全和参数提示，逐步引导用户构建完整命令：

```bash
hcloud --interactive  # 逐步引导，适合不熟悉命令的用户
```

华为云CLI 默认采用非交互模式，每次执行单条命令后自动退出。启用交互模式后，CLI 将进入持续会话状态，提供智能补全的能力。
更多用法详见：**华为云CLI [使用手册](docs/zh-cn/usage.md)**

### 输出格式控制

华为云CLI 支持 JSON、表格和 TSV 三种输出格式，通过 `--cli-output` 指定：

```bash
hcloud ECS ListFlavors --cli-output=json   # JSON（默认）
hcloud ECS ListFlavors --cli-output=table  # 表格
hcloud ECS ListFlavors --cli-output=tsv    # TSV
```

### 查询过滤

华为云CLI 支持基于 JMESPath 语法的查询过滤，通过 `--cli-query` 从 API 响应中提取和转换所需字段：

```bash
hcloud ECS ListFlavors --cli-query="flavors[*].name"                         # 提取名称列表
hcloud ECS ListFlavors --cli-query="flavors[?vcpus=='32'].{id:id, ram:ram}"  # 按状态筛选
```

> JMESPath 语法参考：[jmespath.org](https://jmespath.org/tutorial.html)

### 结果轮询（Waiter）

华为云CLI 支持对 API 响应进行周期性轮询，等待目标字段达到预期值，适用于创建 ECS、挂载磁盘等需要等待资源就绪的异步操作场景：

```bash
hcloud ECS ShowServer --server_id=<id> --cli-waiter='{"expr":"server.status","to":"ACTIVE","timeout":300}'
```

---

## 更多文档

| 主题     | 链接                                |
|:---------|:----------------------------------|
| 配置与凭证 | [配置](docs/zh-cn/configuration.md) |
| 安装与升级 | [指南](docs/zh-cn/installation.md)  |
| 使用手册   | [手册](docs/zh-cn/usage.md)         |

---

## 支持

- **问题反馈**：提交 [Issue](https://github.com/huaweicloud/huaweicloud-cli/issues)
- **版本发布**：查看 [Releases](https://github.com/huaweicloud/huaweicloud-cli/releases)

---

## 许可证

- **代码**：本项目源代码采用 [MIT License](LICENSE) 许可
- **文档**：本项目文档采用 [知识共享署名 4.0 国际许可协议 (CC BY 4.0)](https://creativecommons.org/licenses/by/4.0/deed.zh) 许可
