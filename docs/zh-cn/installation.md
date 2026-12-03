# 安装与升级

华为云命令行工具（简称 `华为云CLI`）面向 macOS、Linux、Windows 操作系统提供安装包。安装完成后，可在本机通过 hcloud 命令（Windows 系统使用 hcloud.exe）调用 CLI 功能。

## 下载安装包

请根据您的操作系统下载对应的安装包。解压后将 hcloud 二进制文件放入已加入 `PATH` 环境变量的目录中。
开源平台已发布的各版本详见 [GitHub Releases](https://github.com/baixinsui/huaweicloud-cli/releases)（包名为 `huaweicloud-cli-<版本>-<系统>-<架构>.tar.gz` 或 `.zip`）。

## 一键安装

当前支持在 MacOS 和 Linux 系统上一键安装华为云CLI。

```bash
# 下载并安装最新版本的CLI（-y 表示非交互安装）
curl -fsSL https://raw.githubusercontent.com/baixinsui/huaweicloud-cli/main/install.sh | bash -s -- -y
```

对于一些安全要求较高、对下载源有较高要求的环境，可先下载该脚本，审查通过后在本地执行以完成安装。

## 升级已有 CLI

华为云CLI的系统参数中提供了用于一键升级的 `update` 指令，会从 GitHub Releases 获取最新版本、校验 SHA256 后替换当前二进制：

```bash
hcloud update
华为云命令行工具将更新到最新版本,是否继续?(y/N): y
更新成功
```

此外，也可从 [GitHub Releases](https://github.com/baixinsui/huaweicloud-cli/releases/latest) 下载新版本安装包，解压后替换原有 hcloud 二进制文件完成升级。

## 从源码构建

构建执行机的环境要求：
- go版本不低于1.26
- git版本不低于1.5.3（支持submodule）
- 网络环境可正常访问 GitHub 以下载依赖包

以Linux环境作为参考，执行以下命令完成构建（Windows操作系统将`-o hcloud`替换为`-o hcloud.exe`）

```bash
git clone https://github.com/baixinsui/huaweicloud-cli.git
cd huaweicloud-cli
go mod vendor
go mod tidy
go build -o hcloud ./cmd/hcloud
sudo mv hcloud /usr/local/bin/
```

## 常见问题

- 执行hcloud命令时提示 `command not found`：确认hcloud二进制文件所在目录是否已加入 `PATH` 环境变量中，配置完成后需重启命令行工具。
- 执行hcloud命令时提示 `hcloud: cannot execute binary file: Exec format error`：核实当前执行机的操作系统与架构，在CLI [Releases](https://github.com/baixinsui/huaweicloud-cli/releases)中下载正确的包。
