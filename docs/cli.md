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

Linux/macOS 的 `go install` 生成名为 `lynguage` 的命令。下文示例使用 Windows 的 `Lynguage`；在区分大小写的系统上使用 `lynguage`。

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

生成文件包含集合算法、字符串函数及相关运行时支持，只依赖 Go 标准库，可独立执行 `go build main.go`。数据结构、函数签名和错误语义见[语言手册](manual.md)；如何选择集合和使用回调见[开发者指南](developer-guide.md)。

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
| `1` | 源文件读取、词法、语法、类型检查、编译或未捕获的语言运行时异常 |
| `2` | 子命令、选项或参数无效 |

`run --transpile` 执行生成程序时，命令行工具传递该程序的非零退出状态。

正常输出写入标准输出。用法错误、编译错误和未捕获的运行时异常写入标准错误。

程序内 `read_file`、`write_file`、`parse_int`、`parse_float` 返回的 `Err` 是普通值，本身不导致非零退出状态。被 `try/catch` 处理的容器越界、无值 `unwrap` 等异常也不会使成功执行到末尾的程序失败。
