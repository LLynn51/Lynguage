# Lynguage 命令行工具

命令行工具读取 `.lyn` 文件，完成词法分析、语法分析和静态类型检查，然后选择字节码虚拟机或 Go 转译后端。

## Windows 安装

在仓库根目录运行：

```powershell
.\scripts\install.ps1
```

默认安装位置是 `%LOCALAPPDATA%\Lynguage\bin\Lynguage.exe`。脚本设置用户级 `LYNGUAGE_HOME`，并把安装目录加入用户级 `PATH`。

打开新的终端后检查安装：

```powershell
Lynguage --help
```

指定安装目录：

```powershell
.\scripts\install.ps1 -InstallDir 'D:\Tools\Lynguage\bin'
```

不修改用户环境变量：

```powershell
.\scripts\install.ps1 `
    -InstallDir 'D:\Tools\Lynguage\bin' `
    -ConfigureUserEnvironment:$false
```

通过 `LYNGUAGE_HOME` 获取安装目录：

```powershell
$env:LYNGUAGE_HOME
```

## 从源码构建

Windows：

```powershell
go build -trimpath -o 'D:\Tools\Lynguage\bin\Lynguage.exe' .\cmd\lynguage
```

Linux 和 macOS：

```bash
go install ./cmd/lynguage
```

从源码构建需要 Go 1.22 或更高版本。

## 命令

### 使用字节码虚拟机运行

```powershell
Lynguage run .\main.lyn
```

该命令不启动 Go 工具链。

### 转译并运行

```powershell
Lynguage run --transpile .\main.lyn
```

该命令生成临时 Go 源码，调用 `go build`，然后运行生成的程序。系统需要安装可用的 Go 工具链。

### 输出 Go 源码

```powershell
Lynguage emit-go .\main.lyn
```

生成的完整 Go 源码写入标准输出。可以重定向到文件：

```powershell
Lynguage emit-go .\main.lyn | Set-Content -Encoding utf8 .\main.go
```

### 查看帮助

```powershell
Lynguage --help
Lynguage help
Lynguage run --help
```

## 路径和工作目录

命令行中的源码路径相对于当前工作目录解析。程序调用 `read_file` 和 `write_file` 时，相对路径也以该工作目录为基准。

```powershell
Set-Location D:\Projects\sample
Lynguage run .\main.lyn
```

此时程序中的 `read_file("data.txt")` 读取 `D:\Projects\sample\data.txt`。

## 输出和退出状态

| 状态 | 含义 |
| ---: | --- |
| `0` | 命令执行成功或帮助信息正常输出 |
| `1` | 文件读取、词法、语法、类型检查、编译或 VM 运行失败 |
| `2` | 子命令、选项或参数无效 |

`run --transpile` 执行生成程序时，命令行工具传递该程序的非零退出状态。

正常输出写入标准输出。用法错误、编译错误和未捕获的运行时异常写入标准错误。
