# 内嵌 com0com 并采用按需提权策略

## Status

accepted

## Context

Windows 10/11 本机默认不含虚拟串口对，用户希望工具能直接内置安装与管理虚拟串口驱动，实现无物理串口线联调。同时，日常收发串口数据与编辑预设并不需要管理员权限，只有安装驱动与增删虚拟 COM 对需要提权。

## Decision

1. 采用开源的 `com0com 3.0.0.0 signed` 作为内置虚拟串口驱动后端（通过 `go:embed` 嵌入安装包或驱动目录），在用户点击安装/管理时释放到 `%AppData%\serial-simulator\drivers\com0com\` 并调用 `setup.exe` / `setupc.exe` 执行操作。
2. **（已更新）** 构建脚本通过 `mt.exe` 嵌入 `app.manifest`（`requireAdministrator`），双击启动即通过 UAC 以管理员身份运行（与 `defender-manager` 保持一致）；代码内仍保留 `IsAdmin()` 检查与 PnP 串口对解析回退，便于非提权环境调试。
3. 虚拟串口对创建后在系统中持久保留，由用户手动增删。

## Considered Options

- **仅支持外部串口（不内置驱动）**：零风险但无法满足开箱即用的无硬件联调诉求。
- **使用 SerialLoom / usbip-win2**：利用微软签名驱动规避测试模式，但依赖链更重、版本较新且难以精简内嵌。
- **强制每次启动都要求管理员权限**：减少切换步骤，但日常调参发数每次都弹 UAC，体验差。

## Consequences

- 在开启 Secure Boot 的部分 Windows 10/11 环境下，`com0com` 旧交叉证书可能触发设备管理器 **Error Code 52**。软件必须在「虚拟串口」页检测该错误码并给出明确的中文排查指引（关闭 Secure Boot 或启用测试签名模式），绝不能静默失败。
- 若构建环境无法下载官方驱动压缩包，程序保留 `%AppData%\serial-simulator\drivers\com0com\` 本地放置与界面“选择安装包”兜底入口。
