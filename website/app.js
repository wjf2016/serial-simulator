(function () {
  "use strict";

  const I18N = {
    zh: {
      pageTitle: "串口设备模拟器 — Windows 通用串口外设调试工具",
      pageDesc:
        "基于 Go + MyGo 开发的通用 Windows 串口设备模拟工具，内置可视化字段积木、应答规则、大华 ACS-30AB 与映拓 QY-A126 预设，以及 com0com 虚拟串口管理。",
      skipToContent: "跳至主要内容",
      brandName: "串口设备模拟器",
      navLabel: "主导航",
      menuToggle: "展开菜单",
      menuLabel: "菜单",
      navSandbox: "帧预览",
      navModules: "核心模块",
      navPresets: "内置预设",
      navQuickstart: "快速上手",
      navFaq: "常见问题",
      langToggleAria: "Switch language to English",
      heroEyebrow: "Go + MyGo · Windows 10/11 (amd64) · v1.0.0",
      heroTitle: "无硬件联调的<br />串口设备模拟器",
      heroLead:
        "通过可视化的「设备预设 + 变量 + 工作模式 + 字段积木 + 应答规则」配置，快速模拟电子计价秤、仪表与传感器等 RS232 / USB 串口外设；原生支持简体中文与英语界面（未匹配系统语言时自动回退英语），并内置 com0com 虚拟串口驱动管理。",
      heroCtaDownload: "下载 Windows 版 (v1.0.0)",
      heroCtaPrimary: "浏览 GitHub 源码",
      heroCtaSecondary: "试玩实时帧预览",
      specBuiltinsLabel: "内置预设",
      specBuiltinsVal: "3 套",
      specSegmentsLabel: "字段积木",
      specSegmentsVal: "4 类",
      specLangLabel: "界面语言",
      specLangVal: "中 / EN",
      specDriverLabel: "虚拟串口",
      sandboxTitle: "实时帧编码控制台",
      simPresetLabel: "设备预设",
      simModeLabel: "工作模式",
      simPriceLabel: "单价 (元/kg)",
      simZeroBtn: "置零",
      simDriftBtn: "零漂 -0.020",
      simStableOn: "稳定 (S)",
      simStableOff: "波动 (U)",
      simTotalPrefix: "总价",
      simWeightLabelNet: "净重 (kg)",
      simWeightLabelRaw: "重量 (kg)",
      simWeightLabelVal: "读数",
      frameBytesLabel: "输出字节流",
      frameNoOutput: "（当前模式无主动输出）",
      sandboxNote:
        "编码逻辑与项目 Go 后端 protocol/format.go 保持一致，可直接拖动滑块观察定长补零、符号位与溢位告警。",
      modulesTitle: "三大核心工作区",
      modulesDesc:
        "桌面端采用清晰的 Run / Config / Virtual COM 三页结构，从虚拟串口创建到报文调试全程一站完成。",
      tabRun: "01 模拟运行",
      tabConfig: "02 设备配置",
      tabVcom: "03 虚拟串口",
      runF1Title: "端口枚举与即时切换",
      runF1Desc:
        "自动识别系统 COM 口与虚拟串口对，运行期间可随时切换设备预设与工作模式，并一键跳转至虚拟串口管理页。",
      runF2Title: "变量联动与测试套件",
      runF2Desc:
        "支持置零、稳定状态开关、调重后延迟恢复稳定（默认 800 ms）、模拟零漂偏移（默认 -0.020）、常用值快捷按钮及手动单发一帧。",
      runF3Title: "帧预览与通讯日志",
      runF3Desc:
        "实时展示控制符标注文本、HEX 字节流、字节数与定长溢位告警；日志支持 ALL/TX/RX 筛选、ASCII/HEX 切换、导出与清空。",
      cfgF1Title: "四类可视化字段积木",
      cfgF1Desc:
        "告别占位符 DSL 与脚本引擎。通过固定字节（fixed）、缩放整数（scaled_int）、小数文本（decimal_text）与状态文本（state_text）自由拼装报文。",
      cfgF2Title: "指令应答与模式切换",
      cfgF2Desc:
        "支持精确 / 前缀匹配、忽略尾部 CR/LF 与仅应答模式限制；命中后可回发当前帧、指定模式帧、固定字节，或无回发直接切换工作模式。",
      cfgF3Title: "JSON 持久化与导入导出",
      cfgF3Desc:
        "预设保存于 %AppData%\\serial-simulator\\presets\\，支持新建、复制、删除、导入/导出 JSON、打开配置目录与恢复内置默认。",
      vcomF1Title: "内置签名驱动",
      vcomF1Desc:
        "通过 go:embed 内嵌已数字签名的 Setup_com0com_v3.0.0.0_W7_x64_signed.exe，支持一键静默安装/卸载，并提供本地安装包兜底选择入口。",
      vcomF2Title: "持久虚拟串口对",
      vcomF2Desc:
        "嵌入 requireAdministrator UAC 清单，按需创建或删除互通端口（如 COM10 ↔ COM11），创建后持久保留供反复联调使用。",
      vcomF3Title: "签名拦截自动检测",
      vcomF3Desc:
        "自动识别 Windows 设备管理器中的 Error Code 52 / 577 签名拦截状态，直接给出清晰的排查步骤而非静默失败。",
      blocksTitle: "四类字段积木（Segment Blocks）",
      segFixedTitle: "固定字节",
      segFixedDesc: "ASCII 文本或 Hex 序列，如 STX (02)、空格 (20 20)、帧尾 (0A 0D)。",
      segScaledTitle: "缩放整数变量",
      segScaledDesc: "变量乘以系数后按定宽格式化，可选符号策略与零/空格填充。",
      segDecimalTitle: "小数文本变量",
      segDecimalDesc: "按指定小数位数、总宽度、对齐方向与填充字符输出读数。",
      segStateTitle: "状态文本",
      segStateDesc: "随稳定状态切换输出真/假字符，如映拓 QY-A126 的 S / U。",
      presetsTitle: "内置设备预设规格",
      presetsDesc:
        "开箱即附三套预设 JSON，覆盖主动连续推送、稳定触发推送、指令问答与控制指令模式切换。",
      colPreset: "预设名称",
      colSerial: "串口参数",
      colMode: "工作模式 / 指令",
      colKind: "类型",
      colSample: "示例输出 / 行为",
      pDahuaName: "大华 ACS-30AB",
      pYintuoName: "映拓 QY-A126",
      pGenericName: "通用串口设备示例",
      quickTitle: "快速上手与本地构建",
      quickDesc: "从克隆源码到建立无硬件虚拟串口联调，只需四步。",
      step1Title: "构建桌面端程序",
      step1Desc:
        "在安装了 Go（1.27+）与 Windows SDK mt.exe 的 Windows 10/11 环境中运行构建脚本，产物位于 build\\windows-amd64\\。",
      step2Title: "创建虚拟串口对",
      step2Desc:
        "打开「虚拟串口」页安装内置 com0com 驱动，创建一对互通端口（例如 COM10 ↔ COM11）。",
      step3Title: "选择预设并打开端口",
      step3Desc:
        "切回「模拟运行」页，选择 COM10 与目标设备预设（如大华 ACS-30AB），打开串口开始推送或等待查询。",
      step4Title: "连接待测上位机",
      step4Desc:
        "在被测上位机中选择对端 COM11（保持 9600/8N1 等一致参数），即可完成实时调重、零漂与异常帧测试。",
      copyCmd: "复制命令",
      copiedCmd: "已复制",
      faqTitle: "常见问题与架构决策",
      faq1Q: "为什么在开启 Secure Boot 的设备上提示 Error Code 52 / 577？",
      faq1A:
        "部分启用 Secure Boot 的 Windows 10/11 环境会拦截旧版交叉签名的 com0com 驱动。程序会自动检测并给出指引：可在测试机中关闭 Secure Boot、启用测试签名模式，或直接使用物理 / USB 转串口线联调。",
      faq2Q: "为什么采用字段积木而不是占位符 DSL 或脚本引擎？",
      faq2A:
        "字段积木让预设 JSON 自描述且易于校验，测试人员无需记忆占位符语法或学习脚本语言，即可覆盖定长补零、小数文本、逆序帧尾与状态位切换等常见串口协议（详见 ADR 0002）。",
      faq3Q: "自定义预设与内嵌驱动存放在哪里？",
      faq3A:
        "用户预设保存在 %AppData%\\serial-simulator\\presets\\，com0com 驱动释放至 %AppData%\\serial-simulator\\drivers\\com0com\\。可在「设备配置」页直接打开配置目录或一键恢复内置默认。",
      faq4Q: "软件界面语言如何切换？未匹配系统语言时显示什么？",
      faq4A:
        "桌面端支持简体中文与英语，启动时自动检测 Windows 首选语言；繁体中文及其他未匹配语言默认回退为英语。可在界面顶部随时切换「跟随系统 / 简体中文 / English」，偏好保存于 %AppData%\\serial-simulator\\settings.json。",
      footerCopy: "串口设备模拟器 · 基于 Go + MyGo 构建",
      footerReadmeZh: "中文文档",
      footerReadmeEn: "English Docs",
      overflowScaled: "溢位告警：缩放整数超出定长宽度",
      overflowDecimal: "溢位告警：小数文本超出字节宽度",
      presetDahua: "大华 ACS-30AB",
      presetYintuo: "映拓 QY-A126",
      presetGeneric: "通用串口设备示例",
      unstableHint: "（当前为波动状态，232-2 稳定发送模式暂停推送）",
      unitYuan: "元",
      segLabels: {
        weight5: "净重 (5B)",
        sp2: "空格 (2B)",
        price5: "单价 (5B)",
        total6: "总价 (6B)",
        crlfRev: "帧尾 (0A 0D)",
        stx: "帧头 (STX)",
        weightDec7: "小数净重 (7B)",
        unitKg: "单位 ( KG)",
        stateSU: "状态位 (S/U)",
        weightDec6: "小数重量 (6B)",
        unitKga: "后缀 (kga)",
        unitKgg: "后缀 (kgg)",
        crlf: "帧尾 (0D 0A)",
        prefixVal: "前缀 (VAL=)",
        reading: "读数",
      },
      modeNames: {
        "232-1": "232-1 连续发送 (22B / 417ms)",
        "232-2": "232-2 稳定发送 (7B / 417ms)",
        "232-3": "232-3 应答发送 (收 P 回 11B)",
        "active-net": "主动发送-净重 (kga / 400ms)",
        "active-gross": "主动发送-毛重 (kgg / 400ms)",
        continuous: "定时上报 (1000ms)",
        poll: "问答模式 (收 READ)",
      },
    },
    en: {
      pageTitle: "Serial Device Simulator — Windows Serial Peripheral Debugger",
      pageDesc:
        "A general-purpose Windows serial device simulator built with Go + MyGo. Visual segment blocks, response rules, built-in Dahua ACS-30AB & Yintuo QY-A126 presets, and embedded com0com management.",
      skipToContent: "Skip to main content",
      brandName: "Serial Device Simulator",
      navLabel: "Primary navigation",
      menuToggle: "Open menu",
      menuLabel: "Menu",
      navSandbox: "Frame Lab",
      navModules: "Modules",
      navPresets: "Presets",
      navQuickstart: "Quick Start",
      navFaq: "FAQ",
      langToggleAria: "切换语言为简体中文",
      heroEyebrow: "Go + MyGo · Windows 10/11 (amd64) · v1.0.0",
      heroTitle: "Hardware-Free<br />Serial Device Simulator",
      heroLead:
        "Configure Device Presets, Variables, Work Modes, Segment Blocks, and Response Rules visually to emulate RS232 / USB scales, meters, and sensors — with bilingual Simplified Chinese & English UI (English fallback) and embedded com0com management.",
      heroCtaDownload: "Download Windows (v1.0.0)",
      heroCtaPrimary: "View Source on GitHub",
      heroCtaSecondary: "Try Live Frame Lab",
      specBuiltinsLabel: "Built-in Presets",
      specBuiltinsVal: "3",
      specSegmentsLabel: "Segment Blocks",
      specSegmentsVal: "4 Types",
      specLangLabel: "UI Languages",
      specLangVal: "ZH / EN",
      specDriverLabel: "Virtual COM",
      sandboxTitle: "Live Frame Encoding Console",
      simPresetLabel: "Preset",
      simModeLabel: "Work Mode",
      simPriceLabel: "Unit Price",
      simZeroBtn: "Zero",
      simDriftBtn: "Drift -0.020",
      simStableOn: "Stable (S)",
      simStableOff: "Unstable (U)",
      simTotalPrefix: "Total",
      simWeightLabelNet: "Net Weight (kg)",
      simWeightLabelRaw: "Weight (kg)",
      simWeightLabelVal: "Reading",
      frameBytesLabel: "Encoded Frame Output",
      frameNoOutput: "(No active output in this mode)",
      sandboxNote:
        "Matches the Go backend encoder in protocol/format.go. Drag the sliders to inspect fixed-width padding, sign rules, and overflow warnings.",
      modulesTitle: "Three Focused Workspaces",
      modulesDesc:
        "Structured around Run, Config, and Virtual COM tabs so you can provision linked ports and verify frames in one desktop app.",
      tabRun: "01 Run",
      tabConfig: "02 Config",
      tabVcom: "03 Virtual COM",
      runF1Title: "Port Enumeration & Live Switching",
      runF1Desc:
        "Detects system COM ports and virtual pairs automatically. Switch presets or work modes on the fly with a one-click jump to Virtual COM.",
      runF2Title: "Linked Variables & Test Kit",
      runF2Desc:
        "Includes zeroing, stability toggle, auto-stabilize delay (800 ms default), zero-drift offset (-0.020 default), quick-value buttons, and single-frame send.",
      runF3Title: "Frame Preview & TX/RX Log",
      runF3Desc:
        "Shows control-character annotations, HEX bytes, length, and overflow warnings. Filter logs by ALL/TX/RX, toggle ASCII/HEX, export, or clear.",
      cfgF1Title: "Four Visual Segment Blocks",
      cfgF1Desc:
        "No placeholder DSL or scripting required. Assemble frames with fixed bytes (fixed), scaled integers (scaled_int), decimals (decimal_text), and state flags (state_text).",
      cfgF2Title: "Response Rules & Mode Switching",
      cfgF2Desc:
        "Exact or prefix matching with optional CR/LF ignore and poll-only gating. Reply with active/target mode frames, fixed bytes, or switch modes with no reply.",
      cfgF3Title: "JSON Storage & Portability",
      cfgF3Desc:
        "Presets persist under %AppData%\\serial-simulator\\presets\\. Create, duplicate, delete, import/export JSON, or restore built-in defaults.",
      vcomF1Title: "Embedded Signed Driver",
      vcomF1Desc:
        "Bundles the signed Setup_com0com_v3.0.0.0_W7_x64_signed.exe via go:embed for silent install/uninstall, plus a manual installer picker fallback.",
      vcomF2Title: "Persistent COM Pairs",
      vcomF2Desc:
        "Embeds a requireAdministrator UAC manifest to create or remove linked virtual ports (e.g., COM10 ↔ COM11) that persist across sessions.",
      vcomF3Title: "Signature Block Detection",
      vcomF3Desc:
        "Automatically detects Device Manager Error Code 52 / 577 driver signature blocks and presents clear troubleshooting instructions.",
      blocksTitle: "Four Segment Block Types",
      segFixedTitle: "Fixed Bytes",
      segFixedDesc: "ASCII text or Hex bytes such as STX (02), spaces (20 20), or trailer (0A 0D).",
      segScaledTitle: "Scaled Integer",
      segScaledDesc: "Multiplies a variable by a scale factor with fixed width, sign policy, and zero/space padding.",
      segDecimalTitle: "Decimal Text",
      segDecimalDesc: "Formats floating-point readings with configurable decimals, total width, alignment, and pad char.",
      segStateTitle: "State Text",
      segStateDesc: "Emits true/false text based on stability state, such as S / U in Yintuo QY-A126.",
      presetsTitle: "Built-in Preset Specifications",
      presetsDesc:
        "Ships with three ready-to-use JSON presets covering continuous streaming, stable-only output, poll replies, and mode-switching commands.",
      colPreset: "Preset",
      colSerial: "Serial",
      colMode: "Mode / Command",
      colKind: "Kind",
      colSample: "Sample Output / Behavior",
      pDahuaName: "Dahua ACS-30AB",
      pYintuoName: "Yintuo QY-A126",
      pGenericName: "Generic ASCII Device",
      quickTitle: "Quick Start & Local Build",
      quickDesc: "Go from source clone to hardware-free serial testing in four steps.",
      step1Title: "Build the Desktop App",
      step1Desc:
        "On Windows 10/11 with Go (1.27+) and Windows SDK mt.exe, run the build script to produce build\\windows-amd64\\.",
      step2Title: "Create a Virtual COM Pair",
      step2Desc:
        "Open the Virtual COM tab, install the embedded com0com driver, and create a linked pair (e.g., COM10 ↔ COM11).",
      step3Title: "Pick a Preset & Open Port",
      step3Desc:
        "Switch to the Run tab, choose COM10 and a preset (e.g., Dahua ACS-30AB), and open the port.",
      step4Title: "Connect Host Application",
      step4Desc:
        "Attach your host app under test to COM11 with matching serial settings (e.g., 9600/8N1) to test readings, drift, and edge frames.",
      copyCmd: "Copy Commands",
      copiedCmd: "Copied",
      faqTitle: "FAQ & Architecture Decisions",
      faq1Q: "Why does Device Manager show Error Code 52 / 577 with Secure Boot enabled?",
      faq1A:
        "Some Windows 10/11 devices with Secure Boot enabled block older cross-signed com0com drivers. The app detects this automatically and guides you to disable Secure Boot / enable test signing on test machines, or use physical/USB serial cables.",
      faq2Q: "Why visual segment blocks instead of a template DSL or script engine?",
      faq2A:
        "Segment blocks keep preset JSON self-describing and easy to validate. Testers can model fixed-width zero padding, decimal text, reversed trailers, and state flags without learning DSL syntax (see ADR 0002).",
      faq3Q: "Where are user presets and the extracted driver stored?",
      faq3A:
        "Presets live under %AppData%\\serial-simulator\\presets\\ and the com0com installer extracts to %AppData%\\serial-simulator\\drivers\\com0com\\. Open the directory or restore defaults from the Config tab.",
      faq4Q: "How does desktop UI language switching work?",
      faq4A:
        "The app supports Simplified Chinese and English, detecting the Windows preferred UI language on startup and falling back to English when unmatched (including Traditional Chinese and other locales). Switch anytime from the top bar (System / 简体中文 / English); saved in %AppData%\\serial-simulator\\settings.json.",
      footerCopy: "Serial Device Simulator · Built with Go + MyGo",
      footerReadmeZh: "中文文档",
      footerReadmeEn: "English Docs",
      overflowScaled: "Overflow warning: scaled integer exceeds fixed width",
      overflowDecimal: "Overflow warning: decimal text exceeds byte width",
      presetDahua: "Dahua ACS-30AB",
      presetYintuo: "Yintuo QY-A126",
      presetGeneric: "Generic ASCII Device",
      unstableHint: "(Unstable state — 232-2 stable mode pauses output)",
      unitYuan: "",
      segLabels: {
        weight5: "Net (5B)",
        sp2: "Spaces (2B)",
        price5: "Price (5B)",
        total6: "Total (6B)",
        crlfRev: "Trailer (0A 0D)",
        stx: "STX (02)",
        weightDec7: "Decimal Net (7B)",
        unitKg: "Unit ( KG)",
        stateSU: "State (S/U)",
        weightDec6: "Decimal (6B)",
        unitKga: "Suffix (kga)",
        unitKgg: "Suffix (kgg)",
        crlf: "CRLF (0D 0A)",
        prefixVal: "Prefix (VAL=)",
        reading: "Reading",
      },
      modeNames: {
        "232-1": "232-1 Continuous (22B / 417ms)",
        "232-2": "232-2 Stable (7B / 417ms)",
        "232-3": "232-3 Poll (RX: P -> 11B)",
        "active-net": "Active Net (kga / 400ms)",
        "active-gross": "Active Gross (kgg / 400ms)",
        continuous: "Interval Report (1000ms)",
        poll: "Poll Mode (RX: READ)",
      },
    },
  };

  const PRESETS = {
    dahua: {
      serial: "9600 / 8 / N / 1",
      hasPrice: true,
      weightLabelKey: "simWeightLabelNet",
      min: -0.5,
      max: 12.5,
      step: 0.01,
      defaultWeight: 0.2,
      decimals: 3,
      modes: [
        {
          id: "232-1",
          kind: "interval",
          segments: [
            { labelKey: "weight5", kind: "scaled_int", varKey: "weight", scale: 1000, width: 5, sign: "space_minus", pad: "zero" },
            { labelKey: "sp2", kind: "fixed", encoding: "hex", value: "20 20" },
            { labelKey: "price5", kind: "scaled_int", varKey: "unitPrice", scale: 100, width: 5, sign: "none", pad: "space", align: "right" },
            { labelKey: "sp2", kind: "fixed", encoding: "hex", value: "20 20" },
            { labelKey: "total6", kind: "scaled_int", varKey: "totalPrice", scale: 100, width: 6, sign: "none", pad: "space", align: "right" },
            { labelKey: "crlfRev", kind: "fixed", encoding: "hex", value: "0A 0D" },
          ],
        },
        {
          id: "232-2",
          kind: "stable",
          segments: [
            { labelKey: "weight5", kind: "scaled_int", varKey: "weight", scale: 1000, width: 5, sign: "space_minus", pad: "zero" },
            { labelKey: "crlfRev", kind: "fixed", encoding: "hex", value: "0A 0D" },
          ],
        },
        {
          id: "232-3",
          kind: "poll",
          segments: [
            { labelKey: "stx", kind: "fixed", encoding: "hex", value: "02" },
            { labelKey: "weightDec7", kind: "decimal_text", varKey: "weight", width: 7, decimals: 3, sign: "none", pad: "space", align: "right" },
            { labelKey: "unitKg", kind: "fixed", encoding: "ascii", value: " KG" },
          ],
        },
      ],
    },
    yintuo: {
      serial: "9600 / 8 / N / 1",
      hasPrice: false,
      weightLabelKey: "simWeightLabelRaw",
      min: 0,
      max: 15,
      step: 0.01,
      defaultWeight: 0.24,
      decimals: 3,
      modes: [
        {
          id: "active-net",
          kind: "interval",
          segments: [
            { labelKey: "stateSU", kind: "state_text", trueValue: "S", falseValue: "U" },
            { labelKey: "sp2", kind: "fixed", encoding: "hex", value: "20 20" },
            { labelKey: "weightDec6", kind: "decimal_text", varKey: "weight", width: 6, decimals: 3, sign: "none", pad: "zero", align: "right" },
            { labelKey: "unitKga", kind: "fixed", encoding: "ascii", value: "kga" },
            { labelKey: "crlf", kind: "fixed", encoding: "hex", value: "0D 0A" },
          ],
        },
        {
          id: "active-gross",
          kind: "interval",
          segments: [
            { labelKey: "stateSU", kind: "state_text", trueValue: "S", falseValue: "U" },
            { labelKey: "sp2", kind: "fixed", encoding: "hex", value: "20 20" },
            { labelKey: "weightDec6", kind: "decimal_text", varKey: "weight", width: 6, decimals: 3, sign: "none", pad: "zero", align: "right" },
            { labelKey: "unitKgg", kind: "fixed", encoding: "ascii", value: "kgg" },
            { labelKey: "crlf", kind: "fixed", encoding: "hex", value: "0D 0A" },
          ],
        },
      ],
    },
    generic: {
      serial: "9600 / 8 / N / 1",
      hasPrice: false,
      weightLabelKey: "simWeightLabelVal",
      min: -20,
      max: 100,
      step: 0.1,
      defaultWeight: 25.6,
      decimals: 2,
      modes: [
        {
          id: "continuous",
          kind: "interval",
          segments: [
            { labelKey: "prefixVal", kind: "fixed", encoding: "ascii", value: "VAL=" },
            { labelKey: "reading", kind: "decimal_text", varKey: "weight", width: 0, decimals: 2, sign: "none", pad: "space", align: "right" },
            { labelKey: "crlf", kind: "fixed", encoding: "hex", value: "0D 0A" },
          ],
        },
        {
          id: "poll",
          kind: "poll",
          segments: [
            { labelKey: "prefixVal", kind: "fixed", encoding: "ascii", value: "VAL=" },
            { labelKey: "reading", kind: "decimal_text", varKey: "weight", width: 0, decimals: 2, sign: "none", pad: "space", align: "right" },
            { labelKey: "crlf", kind: "fixed", encoding: "hex", value: "0D 0A" },
          ],
        },
      ],
    },
  };

  function detectInitialLang() {
    const params = new URLSearchParams(window.location.search);
    const q = params.get("lang");
    if (q === "en" || q === "zh") {
      return q;
    }
    try {
      const saved = window.localStorage.getItem("serial-sim-lang");
      if (saved === "en" || saved === "zh") {
        return saved;
      }
    } catch (e) {
      // ignore storage errors
    }
    const navLang = (navigator.language || "zh").toLowerCase();
    return navLang.indexOf("zh") === 0 ? "zh" : "en";
  }

  let currentLang = detectInitialLang();
  let state = {
    presetId: "dahua",
    modeId: "232-1",
    weight: 0.2,
    unitPrice: 2.0,
    stable: true,
    drift: false,
  };

  function t(key) {
    const dict = I18N[currentLang] || I18N.zh;
    return dict[key] || I18N.zh[key] || key;
  }

  // Matches internal/protocol/format.go byte encoding
  function hexToBytes(str) {
    const tokens = str.trim().split(/\s+/);
    const out = [];
    for (let i = 0; i < tokens.length; i++) {
      if (tokens[i]) {
        out.push(parseInt(tokens[i], 16));
      }
    }
    return out;
  }

  function asciiToBytes(str) {
    const out = [];
    for (let i = 0; i < str.length; i++) {
      out.push(str.charCodeAt(i) & 0xff);
    }
    return out;
  }

  function formatScaledInt(seg, val) {
    const scale = seg.scale || 1;
    let n = Math.round(val * scale);
    const neg = n < 0;
    if (neg) {
      n = -n;
    }
    let digits = String(n);
    const padChar = seg.pad === "zero" ? "0" : " ";
    let warn = "";
    const sign = seg.sign || "none";
    if (sign === "space_minus" || sign === "plus_minus") {
      let signChar = sign === "plus_minus" ? "+" : " ";
      if (neg) {
        signChar = "-";
      }
      const digitWidth = seg.width - 1;
      if (seg.width > 0 && digits.length > digitWidth) {
        warn = t("overflowScaled") + " (" + digits + " > " + digitWidth + ")";
      }
      while (digits.length < digitWidth) {
        digits = padChar + digits;
      }
      return { text: signChar + digits, warn: warn };
    }
    if (neg) {
      digits = "-" + digits;
    }
    if (seg.width > 0) {
      if (digits.length > seg.width) {
        warn = t("overflowScaled") + " (" + digits + " > " + seg.width + ")";
      } else {
        while (digits.length < seg.width) {
          digits = seg.align === "left" ? digits + padChar : padChar + digits;
        }
      }
    }
    return { text: digits, warn: warn };
  }

  function formatDecimalText(seg, val) {
    const decimals = seg.decimals || 0;
    const epsilon = Math.pow(10, -(decimals + 1)) * 5;
    let v = Math.abs(val) < epsilon ? 0 : val;
    let s = v.toFixed(decimals);
    if (seg.sign === "plus_minus" && v >= 0) {
      s = "+" + s;
    } else if (seg.sign === "space_minus" && v >= 0) {
      s = " " + s;
    }
    const padChar = seg.pad === "zero" ? "0" : " ";
    let warn = "";
    if (seg.width > 0) {
      if (s.length > seg.width) {
        warn = t("overflowDecimal") + " (" + s + " > " + seg.width + ")";
      } else if (s.length < seg.width) {
        let pad = "";
        for (let i = 0; i < seg.width - s.length; i++) {
          pad += padChar;
        }
        if (seg.align === "left") {
          s = s + pad;
        } else if (padChar === "0" && s.charAt(0) === "-") {
          s = "-" + pad + s.slice(1);
        } else {
          s = pad + s;
        }
      }
    }
    return { text: s, warn: warn };
  }

  function bytesToReadable(bytes) {
    const map = {
      0x02: "<STX>",
      0x09: "<TAB>",
      0x0a: "<LF>",
      0x0d: "<CR>",
    };
    let out = "";
    for (let i = 0; i < bytes.length; i++) {
      const b = bytes[i];
      if (map[b]) {
        out += map[b];
      } else if (b === 0x20) {
        out += "·";
      } else if (b >= 0x21 && b <= 0x7e) {
        out += String.fromCharCode(b);
      } else {
        out += "<" + b.toString(16).toUpperCase().padStart(2, "0") + ">";
      }
    }
    return out;
  }

  function bytesToHex(bytes) {
    const parts = [];
    for (let i = 0; i < bytes.length; i++) {
      parts.push(bytes[i].toString(16).toUpperCase().padStart(2, "0"));
    }
    return parts.join(" ");
  }

  const dom = {
    header: document.getElementById("site-header"),
    headerInner: document.getElementById("header-inner"),
    menu: document.getElementById("site-menu"),
    langToggle: document.getElementById("lang-toggle"),
    presetSelect: document.getElementById("sim-preset"),
    modeSelect: document.getElementById("sim-mode"),
    weightInput: document.getElementById("sim-weight"),
    weightLabel: document.getElementById("sim-weight-label"),
    weightOut: document.getElementById("sim-weight-out"),
    priceGroup: document.getElementById("price-control-group"),
    priceInput: document.getElementById("sim-price"),
    priceOut: document.getElementById("sim-price-out"),
    btnZero: document.getElementById("btn-zero"),
    btnStable: document.getElementById("btn-stable"),
    btnDrift: document.getElementById("btn-drift"),
    computedTotal: document.getElementById("computed-total"),
    serialParams: document.getElementById("frame-serial-params"),
    signalLed: document.getElementById("signal-led"),
    byteCount: document.getElementById("frame-byte-count"),
    frameTxt: document.getElementById("frame-txt"),
    frameHex: document.getElementById("frame-hex"),
    segStrip: document.getElementById("segment-strip"),
    frameWarn: document.getElementById("frame-warning"),
    copyBtn: document.getElementById("copy-build-btn"),
    buildCmd: document.getElementById("build-cmd"),
    presetsTable: document.getElementById("presets-table"),
  };

  function populatePresetOptions() {
    const opts = dom.presetSelect.options;
    opts[0].textContent = t("presetDahua");
    opts[1].textContent = t("presetYintuo");
    opts[2].textContent = t("presetGeneric");
  }

  function populateModeOptions() {
    const preset = PRESETS[state.presetId];
    dom.modeSelect.innerHTML = "";
    const modeNames = t("modeNames");
    for (let i = 0; i < preset.modes.length; i++) {
      const m = preset.modes[i];
      const opt = document.createElement("option");
      opt.value = m.id;
      opt.textContent = modeNames[m.id] || m.id;
      dom.modeSelect.appendChild(opt);
    }
    dom.modeSelect.value = state.modeId;
  }

  function renderFrame() {
    const preset = PRESETS[state.presetId];
    let mode = preset.modes[0];
    for (let i = 0; i < preset.modes.length; i++) {
      if (preset.modes[i].id === state.modeId) {
        mode = preset.modes[i];
        break;
      }
    }

    const effectiveWeight = state.weight + (state.drift ? -0.02 : 0);
    const totalPrice = Math.max(0, Math.round(effectiveWeight * state.unitPrice * 100) / 100);
    const vals = {
      weight: effectiveWeight,
      unitPrice: state.unitPrice,
      totalPrice: totalPrice,
    };

    dom.serialParams.textContent = preset.serial;
    dom.weightLabel.textContent = t(preset.weightLabelKey);
    dom.weightOut.textContent = effectiveWeight.toFixed(preset.decimals);
    dom.priceGroup.hidden = !preset.hasPrice;
    dom.priceOut.textContent = state.unitPrice.toFixed(2);
    dom.btnStable.textContent = state.stable ? t("simStableOn") : t("simStableOff");
    dom.btnStable.classList.toggle("is-on", state.stable);
    dom.btnStable.setAttribute("aria-pressed", String(state.stable));
    dom.btnDrift.classList.toggle("is-on", state.drift);
    dom.btnDrift.setAttribute("aria-pressed", String(state.drift));

    if (preset.hasPrice) {
      const suffix = t("unitYuan") ? " " + t("unitYuan") : "";
      dom.computedTotal.textContent = t("simTotalPrefix") + ": " + totalPrice.toFixed(2) + suffix;
    } else {
      dom.computedTotal.textContent = "";
    }

    dom.signalLed.classList.toggle("is-unstable", !state.stable);
    dom.signalLed.classList.toggle("is-off", mode.kind === "stable" && !state.stable);

    const bytes = [];
    const warnings = [];
    const segLabels = t("segLabels");
    dom.segStrip.innerHTML = "";

    for (let i = 0; i < mode.segments.length; i++) {
      const seg = mode.segments[i];
      let segBytes = [];
      if (seg.kind === "fixed") {
        segBytes = seg.encoding === "hex" ? hexToBytes(seg.value) : asciiToBytes(seg.value);
      } else if (seg.kind === "scaled_int") {
        const res = formatScaledInt(seg, vals[seg.varKey] || 0);
        if (res.warn) {
          warnings.push(res.warn);
        }
        segBytes = asciiToBytes(res.text);
      } else if (seg.kind === "decimal_text") {
        const res = formatDecimalText(seg, vals[seg.varKey] || 0);
        if (res.warn) {
          warnings.push(res.warn);
        }
        segBytes = asciiToBytes(res.text);
      } else if (seg.kind === "state_text") {
        segBytes = asciiToBytes(state.stable ? seg.trueValue : seg.falseValue);
      }
      for (let j = 0; j < segBytes.length; j++) {
        bytes.push(segBytes[j]);
      }

      const chip = document.createElement("span");
      chip.className = "seg-chip";
      chip.setAttribute("data-kind", seg.kind);
      chip.textContent = (segLabels[seg.labelKey] || seg.kind) + " · " + segBytes.length + "B";
      dom.segStrip.appendChild(chip);
    }

    dom.byteCount.textContent = bytes.length + " B";
    dom.frameTxt.textContent = bytesToReadable(bytes);
    dom.frameHex.textContent = bytesToHex(bytes);

    if (mode.kind === "stable" && !state.stable) {
      warnings.unshift(t("unstableHint"));
    }
    if (warnings.length > 0) {
      dom.frameWarn.textContent = warnings.join(" · ");
      dom.frameWarn.hidden = false;
    } else {
      dom.frameWarn.hidden = true;
    }
  }

  function applyTableLabels() {
    if (!dom.presetsTable) {
      return;
    }
    dom.presetsTable.style.setProperty("--col-2", '"' + t("colSerial") + '"');
    dom.presetsTable.style.setProperty("--col-3", '"' + t("colMode") + '"');
    dom.presetsTable.style.setProperty("--col-4", '"' + t("colKind") + '"');
    dom.presetsTable.style.setProperty("--col-5", '"' + t("colSample") + '"');
  }

  function applyLanguage(lang) {
    currentLang = lang === "en" ? "en" : "zh";
    document.documentElement.lang = currentLang === "zh" ? "zh-CN" : "en";
    document.title = t("pageTitle");

    const metaDesc = document.querySelector('meta[name="description"]');
    if (metaDesc) {
      metaDesc.setAttribute("content", t("pageDesc"));
    }

    const nodes = document.querySelectorAll("[data-i18n]");
    for (let i = 0; i < nodes.length; i++) {
      const el = nodes[i];
      const key = el.getAttribute("data-i18n");
      const val = t(key);
      if (key === "heroTitle") {
        el.innerHTML = val;
      } else {
        el.textContent = val;
      }
    }

    const ariaNodes = document.querySelectorAll("[data-i18n-aria]");
    for (let i = 0; i < ariaNodes.length; i++) {
      const el = ariaNodes[i];
      el.setAttribute("aria-label", t(el.getAttribute("data-i18n-aria")));
    }

    dom.langToggle.setAttribute("aria-label", t("langToggleAria"));
    const badges = dom.langToggle.querySelectorAll("[data-lang-badge]");
    for (let i = 0; i < badges.length; i++) {
      badges[i].classList.toggle("is-active", badges[i].getAttribute("data-lang-badge") === currentLang);
    }

    populatePresetOptions();
    populateModeOptions();
    applyTableLabels();
    renderFrame();
    measureHeader();

    try {
      window.localStorage.setItem("serial-sim-lang", currentLang);
    } catch (e) {
      // ignore storage errors
    }
  }

  // Controls
  dom.presetSelect.addEventListener("change", function () {
    const id = dom.presetSelect.value;
    const preset = PRESETS[id];
    if (!preset) {
      return;
    }
    state.presetId = id;
    state.modeId = preset.modes[0].id;
    state.weight = preset.defaultWeight;
    dom.weightInput.min = String(preset.min);
    dom.weightInput.max = String(preset.max);
    dom.weightInput.step = String(preset.step);
    dom.weightInput.value = String(preset.defaultWeight);
    populateModeOptions();
    renderFrame();
  });

  dom.modeSelect.addEventListener("change", function () {
    state.modeId = dom.modeSelect.value;
    renderFrame();
  });

  dom.weightInput.addEventListener("input", function () {
    state.weight = parseFloat(dom.weightInput.value) || 0;
    renderFrame();
  });

  dom.priceInput.addEventListener("input", function () {
    state.unitPrice = parseFloat(dom.priceInput.value) || 0;
    renderFrame();
  });

  dom.btnZero.addEventListener("click", function () {
    state.weight = 0;
    dom.weightInput.value = "0";
    renderFrame();
  });

  dom.btnStable.addEventListener("click", function () {
    state.stable = !state.stable;
    renderFrame();
  });

  dom.btnDrift.addEventListener("click", function () {
    state.drift = !state.drift;
    renderFrame();
  });

  dom.langToggle.addEventListener("click", function () {
    applyLanguage(currentLang === "zh" ? "en" : "zh");
  });

  dom.copyBtn.addEventListener("click", function () {
    const text = dom.buildCmd.textContent || "";
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(function () {
        dom.copyBtn.textContent = t("copiedCmd");
        window.setTimeout(function () {
          dom.copyBtn.textContent = t("copyCmd");
        }, 1600);
      });
    }
  });

  // WAI-ARIA tabs with roving tabindex & hidden="until-found" beforematch support
  const tabs = Array.prototype.slice.call(document.querySelectorAll('[role="tab"]'));
  const panels = Array.prototype.slice.call(document.querySelectorAll('[role="tabpanel"]'));

  function selectTab(targetTab, shouldFocus) {
    const targetId = targetTab.getAttribute("data-tab-target");
    for (let i = 0; i < tabs.length; i++) {
      const tab = tabs[i];
      const active = tab === targetTab;
      tab.setAttribute("aria-selected", active ? "true" : "false");
      tab.tabIndex = active ? 0 : -1;
    }
    for (let i = 0; i < panels.length; i++) {
      const panel = panels[i];
      if (panel.id === targetId) {
        panel.removeAttribute("hidden");
        panel.tabIndex = 0;
      } else {
        panel.setAttribute("hidden", "until-found");
        panel.removeAttribute("tabindex");
      }
    }
    if (shouldFocus) {
      targetTab.focus();
    }
  }

  for (let i = 0; i < tabs.length; i++) {
    tabs[i].addEventListener("click", function (ev) {
      selectTab(ev.currentTarget, false);
    });
    tabs[i].addEventListener("keydown", function (ev) {
      const idx = tabs.indexOf(ev.currentTarget);
      let nextIdx = -1;
      if (ev.key === "ArrowRight") {
        nextIdx = (idx + 1) % tabs.length;
      } else if (ev.key === "ArrowLeft") {
        nextIdx = (idx - 1 + tabs.length) % tabs.length;
      } else if (ev.key === "Home") {
        nextIdx = 0;
      } else if (ev.key === "End") {
        nextIdx = tabs.length - 1;
      }
      if (nextIdx >= 0) {
        ev.preventDefault();
        selectTab(tabs[nextIdx], true);
      }
    });
  }

  for (let i = 0; i < panels.length; i++) {
    panels[i].addEventListener("beforematch", function (ev) {
      const panelId = ev.currentTarget.id;
      for (let j = 0; j < tabs.length; j++) {
        if (tabs[j].getAttribute("data-tab-target") === panelId) {
          selectTab(tabs[j], false);
          break;
        }
      }
    });
  }

  // Adaptive navbar: switch between popover menu and inline links based on fit
  let lastCollapsedWidth = 0;
  function measureHeader() {
    if (!dom.header || !dom.headerInner || !dom.menu) {
      return;
    }
    const wasWide = dom.header.classList.contains("is-wide");
    const width = dom.header.clientWidth;
    if (!wasWide && lastCollapsedWidth > 0 && width <= lastCollapsedWidth) {
      return;
    }
    let wasOpen = false;
    try {
      wasOpen = dom.menu.matches(":popover-open");
    } catch (e) {
      wasOpen = false;
    }

    dom.header.classList.add("is-measuring");
    dom.header.classList.add("is-wide");
    const fits = dom.headerInner.scrollWidth <= dom.headerInner.clientWidth;
    if (fits) {
      dom.menu.removeAttribute("popover");
      lastCollapsedWidth = 0;
    } else {
      dom.header.classList.remove("is-wide");
      dom.menu.setAttribute("popover", "auto");
      lastCollapsedWidth = width;
      if (wasOpen && typeof dom.menu.showPopover === "function") {
        try {
          dom.menu.showPopover();
        } catch (e) {
          // ignore popover error
        }
      }
    }
    window.requestAnimationFrame(function () {
      dom.header.classList.remove("is-measuring");
    });
  }

  // Close mobile popover when clicking an anchor link
  const menuLinks = dom.menu.querySelectorAll("a");
  for (let i = 0; i < menuLinks.length; i++) {
    menuLinks[i].addEventListener("click", function () {
      if (!dom.header.classList.contains("is-wide") && typeof dom.menu.hidePopover === "function") {
        try {
          dom.menu.hidePopover();
        } catch (e) {
          // ignore
        }
      }
    });
  }

  if (typeof ResizeObserver === "function") {
    const ro = new ResizeObserver(function () {
      measureHeader();
    });
    ro.observe(dom.header);
    ro.observe(dom.menu);
  } else {
    window.addEventListener("resize", measureHeader);
  }

  // Initialize
  applyLanguage(currentLang);
})();
