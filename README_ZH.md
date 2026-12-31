[English](README.md) | **简体中文**

# 串口设备模拟器（Serial Device Simulator）

基于 **Go + MyGo** 开发的通用 Windows 串口设备模拟工具。通过可视化的「设备预设 + 设备变量 + 工作模式 + 字段积木 + 应答规则」配置，无需物理外设即可在 Windows 上模拟各类 RS232 / USB 串口设备（如电子计价秤、仪表、传感器）完成上位机联调。

[官网（中英双语）](https://wjf2016.github.io/serial-simulator/) · [下载最新版本](https://github.com/wjf2016/serial-simulator/releases/latest) · [领域术语表](GLOSSARY.md) · [架构决策记录](docs/adr/)

---

## 核心特性

1. **模拟运行（Run）**
   - 自动枚举系统 COM 口（含虚拟串口对），支持一键跳转到「虚拟串口」页。
   - 实时切换设备预设与工作模式，调整设备变量，计算变量按公式实时联动（如总价 `max(0, round(weight * unitPrice, 2))`）。
   - 内置常用测试套件：置零、稳定状态开关、调重后延迟恢复稳定（默认 `800 ms`）、模拟零漂偏移（默认 `-0.020`）、常用值快捷按钮、手动单发一帧。
   - 实时帧预览（`TXT` 控制符标注 + `HEX` + 字节数 + 定长溢位告警）。
   - 通讯收发日志：支持筛选 `ALL / TX / RX`、`ASCII / HEX` 显示切换、导出与清空。

2. **设备配置（Config）**
   - 预设 JSON 持久化存储于 `%AppData%\serial-simulator\presets\`，首次启动自动释放内置预设。
   - 支持新建、复制、删除、导入 / 导出 JSON、打开配置目录、恢复内置默认预设。
   - **纯可视化字段积木（Segment Block）**：无需编写占位符 DSL 或脚本，自由增删与排序四类积木并即时预览报文：
     - `fixed`：固定字节（ASCII 文本或 Hex 字节序列，如帧头 `02`、空格 `20 20`、帧尾 `0A 0D`）
     - `scaled_int`：缩放整数变量（如净重 ×1000 定宽补零，支持符号策略与填充方式）
     - `decimal_text`：小数文本变量（指定小数位、总宽度、对齐方式与填充字符）
     - `state_text`：状态文本（按当前稳定状态输出真值 / 假值字符，如 `S` / `U`）
   - **指令应答规则（Response Rule）**：支持精确 / 前缀匹配、忽略尾部 `CR/LF`、仅应答模式生效；命中后可回复当前模式帧、指定模式帧、固定字节，或不回发数据并自动切换工作模式（`switchModeId`）。

3. **虚拟串口（com0com）**
   - 内嵌已数字签名的 `Setup_com0com_v3.0.0.0_W7_x64_signed.exe`（释放至 `%AppData%\serial-simulator\drivers\com0com\`），同时支持手动选择本地安装包兜底。
   - 构建产物嵌入 `app.manifest`（`requireAdministrator`），双击启动即以管理员身份运行，可一键静默安装 / 卸载驱动，持久创建或删除虚拟串口对（默认示例 `COM10 ↔ COM11`）。
   - 自动检测设备管理器中的 `Error Code 52 / 577` 驱动签名拦截状态，并给出排查指引。

4. **多语言界面（简体中文 / English）**
   - 启动时自动检测 Windows 系统首选语言；支持**简体中文**与**英语**，其余系统语言（含繁体或未识别语言）自动回退为**英语**。
   - 支持在界面顶部随时切换 `跟随系统 / 简体中文 / English`，实时更新窗口标题、系统托盘菜单与全部页面文案，偏好持久化保存于 `%AppData%\serial-simulator\settings.json`。

---

## 内置设备预设

首次启动会在配置目录释放以下三套内置预设，均可直接运行或复制后按需改造：

### 1. 大华 ACS-30AB（`9600 / 8 / N / 1`）

| 模式 | 类型 | 输出帧说明 | 示例（净重 `0.200 kg`，单价 `2.00 元/kg`） |
| --- | --- | --- | --- |
| `232-0 不发送` | `off` | 无主动输出 | — |
| `232-1 连续发送` | `interval`（`417 ms` ≈ 2.4 帧/秒） | 22 字节：`5B净重 + 2空格 + 5B单价 + 2空格 + 6B总价 + 0A 0D` | `20 30 32 30 30 20 20 20 20 32 30 30 20 20 20 20 20 20 34 30 0A 0D` |
| `232-2 稳定发送` | `stable`（`417 ms`） | 7 字节：`5B净重 + 0A 0D`（仅稳定状态推送） | `20 30 32 30 30 0A 0D` |
| `232-3 应答发送` | `poll` | 收到大写 `P`（`0x50`，可带尾部 `\r\n`）回复 11 字节：`02 + 7B小数净重 + " KG"` | `02 20 20 30 2E 32 30 30 20 4B 47` |

### 2. 映拓 QY-A126（`9600 / 8 / N / 1`，`6 kg / 15 kg` 双量程）

| 模式 / 指令 | 说明 | 示例（重量 `0.240 kg`） |
| --- | --- | --- |
| `主动发送-净重 (kga)` | 每 `400 ms` 推送 `[S\|U]  00.240kga\r\n`，`S` 稳定 / `U` 波动 | `S  00.240kga\r\n` |
| `主动发送-毛重 (kgg)` | 每 `400 ms` 推送 `[S\|U]  00.240kgg\r\n`，`S` 稳定 / `U` 波动 | `S  00.240kgg\r\n` |
| `被动通讯 (<AL>)` | 停止主动发送（暂无被动查询指令） | — |
| 控制指令 `<PB>\t\n` | `3C 50 42 3E 09 0A`，自动切回 `主动发送-净重 (kga)` | 无回发 |
| 控制指令 `<AL>\t\n` | `3C 41 4C 3E 09 0A`，自动切至 `被动通讯 (<AL>)` | 无回发 |

### 3. 通用串口设备示例（`9600 / 8 / N / 1`）

适合作为温湿度计、仪表等自定义设备的起点预设：

- **定时上报**：每 `1000 ms` 上报 `VAL=<读数>\r\n`
- **问答模式**：收到 `READ`（可带 `\r\n`）回复当前读数

---

## 快速上手

1. 从 [Releases](https://github.com/wjf2016/serial-simulator/releases/latest) 下载或本地构建后启动程序（若需安装驱动或创建虚拟串口对，请允许 UAC 提权）。
2. 无物理串口线时，切换到 **「虚拟串口」** 页，安装 `com0com` 驱动并创建一对互通端口（如 `COM10 ↔ COM11`）。
3. 切换到 **「模拟运行」** 页，选择模拟器端口（如 `COM10`）与设备预设，点击打开串口。
4. 将待测上位机连接到对端端口（如 `COM11`），使用相同串口参数（例如 `9600 / 8 / N / 1`）即可完成收发联调。

---

## 目录结构

```text
serial-simulator/
├── assets/                 # 应用图标与托盘图标
├── docs/adr/               # 架构决策记录（ADR）
├── internal/
│   ├── i18n/               # 简体中文/英语双语字典与系统语言检测
│   ├── preset/             # 内置预设定义与 %AppData% JSON 存储
│   ├── protocol/           # 协议结构、公式求值、字段积木编码与应答匹配
│   ├── serialio/           # 串口枚举与定时/应答收发引擎
│   ├── settings/           # 应用设置持久化
│   ├── ui/                 # MyGo 原生三页桌面界面（运行/配置/虚拟串口）
│   └── vcom/               # com0com 驱动内嵌、安装管理与签名状态检测
├── website/                # GitHub Pages 中英双语静态官网源码
├── app.manifest            # Windows UAC 管理员清单
├── build.ps1               # Windows amd64 构建并嵌入清单脚本
├── GLOSSARY.md             # 领域术语表
├── main.go                 # 程序入口
└── mygo.json               # MyGo 应用元数据配置
```

---

## 开发与构建

### 环境要求

- Windows 10 / 11（`amd64`）
- Go（版本见 [go.mod](go.mod)，当前为 `1.27.3`，使用 `go tool mygo` 构建）
- Windows SDK `mt.exe`（用于向构建产物嵌入 `app.manifest` UAC 清单）

### 常用命令

```powershell
# 运行单元测试
go test ./...

# 构建 Windows 可执行文件并嵌入 UAC 清单
.\build.ps1
```

构建产物输出至 `build\windows-amd64\串口设备模拟器.exe`。

---

## 常见问题

### 开启 Secure Boot 时提示 Error Code 52 / 577

部分启用 Secure Boot 的 Windows 10 / 11 设备会拦截旧版交叉签名的 `com0com` 驱动（设备管理器显示 Error Code 52 或 577）。「虚拟串口」页会自动检测该状态并提供指引：可根据测试环境需要关闭 Secure Boot 或启用 Windows 测试签名模式，或改用外部物理串口 / USB 转串口线联调。

### 预设与配置保存在哪里？

- 用户预设目录：`%AppData%\serial-simulator\presets\`
- 虚拟串口驱动释放目录：`%AppData%\serial-simulator\drivers\com0com\`
- 应用偏好设置：`%AppData%\serial-simulator\settings.json`

可在「设备配置」页直接点击「打开配置目录」或「恢复内置默认」。

---

## 相关文档

- 官网源代码：[website/](website/)（通过 [.github/workflows/pages.yml](.github/workflows/pages.yml) 自动部署至 GitHub Pages）
- 领域术语表：[GLOSSARY.md](GLOSSARY.md)
- ADR 0001：[内嵌 com0com 并采用按需提权策略](docs/adr/0001-embed-com0com-and-on-demand-uac.md)
- ADR 0002：[采用可视化字段积木而非占位符 DSL 或脚本引擎](docs/adr/0002-visual-segment-blocks-instead-of-template-dsl.md)
