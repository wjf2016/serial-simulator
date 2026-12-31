package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	u "github.com/egoist/mygo/ui"

	"serial-simulator/internal/vcom"
)

func (a *App) viewVComTab(c *u.Context) {
	st := a.vcomStatus

	u.Scroll(c.Key("vcom-scroll")).FillWidth().Grow(1).MinHeight(0).Children(func() {
		u.Column(c).FillWidth().Gap(12).Padding(0, 4, 8, 0).Children(func() {
			// 驱动状态卡片
			sectionCard(c, "com0com 虚拟串口驱动状态", func() {
				u.Row(c).FillWidth().Gap(10).AlignItems(u.Center).Children(func() {
					if !a.vcomLoaded {
						u.Text(c, "正在检测…").FontSize(12).TextColor(u.Hex(muted))
					} else if st.Installed {
						u.Text(c, "● 已安装 com0com").FontSize(12).Bold().TextColor(u.Hex(okGreen)).Background(u.Hex(okBg)).Radius(4).Padding(3, 9)
						u.Text(c, st.SetupCPath).FontSize(11).TextColor(u.Hex(muted)).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
					} else {
						u.Text(c, "● 未安装 com0com").FontSize(12).Bold().TextColor(u.Hex(warnAmber)).Background(u.Hex(warnBg)).Radius(4).Padding(3, 9)
						u.Text(c, fmt.Sprintf("程序已内嵌 %s（%d KB，数字签名 Valid）", vcom.InstallerFileName, vcom.EmbeddedSize()/1024)).
							FontSize(12).TextColor(u.Hex(muted)).Grow(1).MinWidth(0)
					}
					if a.admin {
						u.Text(c, "管理员权限就绪").FontSize(11).TextColor(u.Hex(okGreen)).Background(u.Hex(okBg)).Radius(4).Padding(3, 8)
					} else {
						u.Text(c, "普通权限（安装/增删需提权）").FontSize(11).TextColor(u.Hex(warnAmber)).Background(u.Hex(warnBg)).Radius(4).Padding(3, 8)
					}
				})

				if st.HasError52 {
					u.Column(c).FillWidth().Background(u.Hex(errBg)).Border(1, u.Hex("#E7B4B4")).Radius(6).Padding(9, 12).Gap(4).Children(func() {
						u.Text(c, "检测到驱动签名阻止（设备管理器 Error Code 52 / 577）").FontSize(12).Bold().TextColor(u.Hex(errRed))
						u.Text(c, "Windows 10/11 在开启 Secure Boot 时会拦截 com0com 旧版交叉签名驱动。排查方法：").FontSize(12).TextColor(u.Hex(ink))
						u.Text(c, "1. 重启进入 BIOS/UEFI，将 Secure Boot（安全启动）设置为 Disabled；或").FontSize(11).TextColor(u.Hex(ink))
						u.Text(c, "2. 在管理员命令行执行：bcdedit /set testsigning on 后重启系统。").FontSize(11).TextColor(u.Hex(ink))
						u.Text(c, "3. 若不想调整系统签名策略，也可改用两根 USB 转串口线物理对接，或安装商业版 VSPD。").FontSize(11).TextColor(u.Hex(muted))
					})
				}

				if st.HasNonStandardClass {
					u.Column(c).FillWidth().Background(u.Hex(warnBg)).Border(1, u.Hex("#E7CA9A")).Radius(6).Padding(9, 12).Gap(4).Children(func() {
						u.Text(c, "检测到虚拟串口未注册到标准「端口 (COM 和 LPT)」设备类").FontSize(12).Bold().TextColor(u.Hex(warnAmber))
						u.Text(c, "Electron（serialport 9.x）等软件仅枚举标准 COM 设备类，可能找不到当前虚拟串口。请点击下方「修复为标准 COM 口」即可恢复识别。").FontSize(11).TextColor(u.Hex(ink))
					})
				}

				if len(st.Devices) > 0 {
					var devSummary []string
					for _, d := range st.Devices {
						if d.ErrorCode != 0 {
							devSummary = append(devSummary, fmt.Sprintf("%s [异常码 %d]", d.Name, d.ErrorCode))
						} else {
							devSummary = append(devSummary, fmt.Sprintf("%s [正常]", d.Name))
						}
					}
					u.Text(c, "设备管理器："+strings.Join(devSummary, " · ")).FontSize(11).TextColor(u.Hex(muted))
				}

				u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
					if u.PrimaryButton(c.Key("vcom-install"), "一键安装内置 com0com").Background(u.Hex(accent)).
						Disabled(a.busy || !a.admin).Clicked() {
						perform(a, "正在静默安装 com0com 虚拟串口驱动…", func() (bool, error) {
							return true, vcom.Install("")
						}, func(_ bool, err error) {
							if err != nil {
								a.setNotice(err.Error(), true)
								return
							}
							a.setNotice("com0com 安装完成，正在刷新状态…", false)
							a.refreshVCom()
							a.refreshPorts()
						})
					}
					if u.Button(c.Key("vcom-install-local"), "选择本地安装包…").Disabled(a.busy || !a.admin).Clicked() {
						a.installLocalVCom()
					}
					if u.Button(c.Key("vcom-open-dir"), "打开驱动目录").Disabled(a.busy).Clicked() {
						if err := vcom.OpenDriversDir(); err != nil {
							a.setNotice("打开驱动目录失败："+err.Error(), true)
						}
					}
					if u.Button(c.Key("vcom-refresh"), "刷新状态").Disabled(a.busy).Clicked() {
						a.refreshVCom()
					}
					u.Spacer(c)
					if st.Installed {
						if u.Button(c.Key("vcom-uninstall"), "卸载驱动").Disabled(a.busy || !a.admin).Clicked() {
							a.uninstallVCom()
						}
					}
				})
				if !a.admin {
					u.Text(c, "提示：安装/卸载驱动与创建/删除虚拟串口对需要管理员权限，请先点击右上角「以管理员身份重启」。").FontSize(11).TextColor(u.Hex(warnAmber))
				}
			})

			// 创建虚拟串口对卡片
			sectionCard(c, "创建虚拟串口对", func() {
				u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
					u.Text(c, "端口 A（模拟器端）").FontSize(12).TextColor(u.Hex(muted))
					u.TextInput(c.Key("vcom-new-a"), &a.newPairA).Width(92).Placeholder("COM10")
					u.Text(c, "↔").FontSize(14).Bold().TextColor(u.Hex(accent))
					u.Text(c, "端口 B（被测软件端）").FontSize(12).TextColor(u.Hex(muted))
					u.TextInput(c.Key("vcom-new-b"), &a.newPairB).Width(92).Placeholder("COM11")
					if u.PrimaryButton(c.Key("vcom-create"), "创建串口对").Background(u.Hex(accent)).
						Disabled(a.busy || !a.admin || !st.Installed).Clicked() {
						pa, pb := a.newPairA, a.newPairB
						perform(a, fmt.Sprintf("正在创建 %s ↔ %s…", pa, pb), func() (bool, error) {
							return true, vcom.CreatePair(pa, pb)
						}, func(_ bool, err error) {
							if err != nil {
								a.setNotice(err.Error(), true)
								return
							}
							a.setNotice(fmt.Sprintf("已创建虚拟串口对 %s ↔ %s。", pa, pb), false)
							a.refreshVCom()
							a.refreshPorts()
						})
					}
				})
				u.Text(c, "说明：创建后端口在系统中持久保留。例如模拟器连 COM10，超级采购+/电子秤测试软件连 COM11 即可互通。").FontSize(11).TextColor(u.Hex(muted))
			})

			// 已有串口对列表
			sectionCard(c, fmt.Sprintf("已创建的虚拟串口对（%d 对）", len(st.Pairs)), func() {
				if !st.Installed {
					u.Text(c, "尚未安装 com0com，请先在上方安装驱动。").FontSize(12).TextColor(u.Hex(muted))
					return
				}
				if len(st.Pairs) == 0 {
					u.Text(c, "当前没有虚拟串口对，点击上方「创建串口对」即可快速生成。").FontSize(12).TextColor(u.Hex(muted))
					return
				}
				for _, pair := range st.Pairs {
					pCopy := pair
					pk := fmt.Sprintf("vcom-pair-%d-", pCopy.Index)
					u.Row(c).FillWidth().Background(u.Hex(paper)).Border(1, u.Hex(border)).Radius(6).Padding(8, 12).Gap(10).AlignItems(u.Center).Children(func() {
						u.Text(c, fmt.Sprintf("#%d", pCopy.Index)).Width(28).FontSize(12).Bold().TextColor(u.Hex(muted))
						u.Row(c).Grow(1).AlignItems(u.Center).Gap(6).Children(func() {
							u.Text(c, pCopy.PortA).FontSize(14).Bold().TextColor(u.Hex(accent))
							u.Text(c, "（模拟器）").FontSize(12).TextColor(u.Hex(muted))
							u.Text(c, "↔").FontSize(14).Bold().TextColor(u.Hex(muted))
							u.Text(c, pCopy.PortB).FontSize(14).Bold().TextColor(u.Hex(okGreen))
							u.Text(c, "（被测软件）").FontSize(12).TextColor(u.Hex(muted))
							if pCopy.Standard {
								u.Text(c, "标准 COM").FontSize(10).TextColor(u.Hex(okGreen)).Background(u.Hex(okBg)).Radius(4).Padding(2, 6)
							} else {
								u.Text(c, "非标准类").FontSize(10).Bold().TextColor(u.Hex(warnAmber)).Background(u.Hex(warnBg)).Radius(4).Padding(2, 6)
							}
						})
						if !pCopy.Standard {
							if u.Button(c.Key(pk+"fix"), "修复为标准 COM 口").Disabled(a.busy || !a.admin).Clicked() {
								perform(a, fmt.Sprintf("正在将 %s ↔ %s 转换为标准 COM 口…", pCopy.PortA, pCopy.PortB), func() (bool, error) {
									return true, vcom.ConvertPairToStandard(pCopy)
								}, func(_ bool, err error) {
									if err != nil {
										a.setNotice(err.Error(), true)
										return
									}
									a.setNotice(fmt.Sprintf("已将 %s ↔ %s 注册到标准「端口 (COM 和 LPT)」类，请在被测软件中点击刷新。", pCopy.PortA, pCopy.PortB), false)
									a.refreshVCom()
									a.refreshPorts()
								})
							}
						}
						if u.PrimaryButton(c.Key(pk+"use"), "使用 "+pCopy.PortA).Background(u.Hex(accent)).Clicked() {
							a.selectedPort = pCopy.PortA
							a.tab = runTab
							a.refreshPorts()
							a.setNotice(fmt.Sprintf("已选中模拟器端口 %s；请在被测软件中选择 %s。", pCopy.PortA, pCopy.PortB), false)
						}
						if u.Button(c.Key(pk+"del"), "删除").Disabled(a.busy || !a.admin).Clicked() {
							a.removeVComPair(pCopy)
						}
					})
				}
			})
		})
	})
}

func (a *App) installLocalVCom() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  a.window,
		Title:   "选择 com0com 安装包 (exe)",
		Filters: []mygo.FileFilter{{Name: "可执行文件", Extensions: []string{"exe"}}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	target := paths[0]
	perform(a, "正在安装所选 com0com 安装包…", func() (bool, error) {
		return true, vcom.Install(target)
	}, func(_ bool, err error) {
		if err != nil {
			a.setNotice(err.Error(), true)
			return
		}
		a.setNotice("com0com 安装完成，正在刷新状态…", false)
		a.refreshVCom()
		a.refreshPorts()
	})
}

func (a *App) uninstallVCom() {
	r, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.window, Title: "卸载 com0com 驱动", Type: mygo.MessageWarning,
		Message:       "确定卸载 com0com 虚拟串口驱动？",
		Detail:        "卸载后所有已创建的虚拟 COM 对会被移除。",
		Buttons:       []string{"取消", "确认卸载"},
		DefaultButton: 0, CancelButton: 0,
	})
	if err != nil || r.Button != 1 {
		return
	}
	perform(a, "正在卸载 com0com…", func() (bool, error) {
		return true, vcom.Uninstall()
	}, func(_ bool, err error) {
		if err != nil {
			a.setNotice(err.Error(), true)
			return
		}
		a.setNotice("已卸载 com0com。", false)
		a.refreshVCom()
		a.refreshPorts()
	})
}

func (a *App) removeVComPair(pair vcom.Pair) {
	r, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.window, Title: "删除虚拟串口对", Type: mygo.MessageWarning,
		Message:       fmt.Sprintf("确定删除 %s ↔ %s ？", pair.PortA, pair.PortB),
		Buttons:       []string{"取消", "确认删除"},
		DefaultButton: 0, CancelButton: 0,
	})
	if err != nil || r.Button != 1 {
		return
	}
	perform(a, fmt.Sprintf("正在删除 %s ↔ %s…", pair.PortA, pair.PortB), func() (bool, error) {
		return true, vcom.RemovePair(pair.Index)
	}, func(_ bool, err error) {
		if err != nil {
			a.setNotice(err.Error(), true)
			return
		}
		a.setNotice(fmt.Sprintf("已删除 %s ↔ %s。", pair.PortA, pair.PortB), false)
		a.refreshVCom()
		a.refreshPorts()
	})
}
