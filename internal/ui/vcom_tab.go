package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	u "github.com/egoist/mygo/ui"

	"serial-simulator/internal/i18n"
	"serial-simulator/internal/vcom"
)

func (a *App) viewVComTab(c *u.Context) {
	st := a.vcomStatus

	u.Scroll(c.Key("vcom-scroll")).FillWidth().Grow(1).MinHeight(0).Children(func() {
		u.Column(c).FillWidth().Gap(12).Padding(0, 4, 8, 0).Children(func() {
			// 驱动状态卡片
			sectionCard(c, i18n.T("vcom.statusTitle"), func() {
				u.Row(c).FillWidth().Gap(10).AlignItems(u.Center).Children(func() {
					if !a.vcomLoaded {
						u.Text(c, i18n.T("vcom.checking")).FontSize(12).TextColor(u.Hex(muted))
					} else if st.Installed {
						u.Text(c, i18n.T("vcom.installed")).FontSize(12).Bold().TextColor(u.Hex(okGreen)).Background(u.Hex(okBg)).Radius(4).Padding(3, 9)
						u.Text(c, st.SetupCPath).FontSize(11).TextColor(u.Hex(muted)).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
					} else {
						u.Text(c, i18n.T("vcom.notInstalled")).FontSize(12).Bold().TextColor(u.Hex(warnAmber)).Background(u.Hex(warnBg)).Radius(4).Padding(3, 9)
						u.Text(c, i18n.Tf("vcom.embeddedDesc", vcom.InstallerFileName, vcom.EmbeddedSize()/1024)).
							FontSize(12).TextColor(u.Hex(muted)).Grow(1).MinWidth(0)
					}
					if a.admin {
						u.Text(c, i18n.T("vcom.adminReady")).FontSize(11).TextColor(u.Hex(okGreen)).Background(u.Hex(okBg)).Radius(4).Padding(3, 8)
					} else {
						u.Text(c, i18n.T("vcom.nonAdminHint")).FontSize(11).TextColor(u.Hex(warnAmber)).Background(u.Hex(warnBg)).Radius(4).Padding(3, 8)
					}
				})

				if st.HasError52 {
					u.Column(c).FillWidth().Background(u.Hex(errBg)).Border(1, u.Hex("#E7B4B4")).Radius(6).Padding(9, 12).Gap(4).Children(func() {
						u.Text(c, i18n.T("vcom.err52Title")).FontSize(12).Bold().TextColor(u.Hex(errRed))
						u.Text(c, i18n.T("vcom.err52Desc")).FontSize(12).TextColor(u.Hex(ink))
						u.Text(c, i18n.T("vcom.err52Step1")).FontSize(11).TextColor(u.Hex(ink))
						u.Text(c, i18n.T("vcom.err52Step2")).FontSize(11).TextColor(u.Hex(ink))
						u.Text(c, i18n.T("vcom.err52Step3")).FontSize(11).TextColor(u.Hex(muted))
					})
				}

				if st.HasNonStandardClass {
					u.Column(c).FillWidth().Background(u.Hex(warnBg)).Border(1, u.Hex("#E7CA9A")).Radius(6).Padding(9, 12).Gap(4).Children(func() {
						u.Text(c, i18n.T("vcom.nonStdTitle")).FontSize(12).Bold().TextColor(u.Hex(warnAmber))
						u.Text(c, i18n.T("vcom.nonStdDesc")).FontSize(11).TextColor(u.Hex(ink))
					})
				}

				if len(st.Devices) > 0 {
					var devSummary []string
					for _, d := range st.Devices {
						if d.ErrorCode != 0 {
							devSummary = append(devSummary, i18n.Tf("vcom.devErrTag", d.Name, d.ErrorCode))
						} else {
							devSummary = append(devSummary, i18n.Tf("vcom.devOkTag", d.Name))
						}
					}
					u.Text(c, i18n.T("vcom.devMgrPrefix")+strings.Join(devSummary, " · ")).FontSize(11).TextColor(u.Hex(muted))
				}

				u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
					if u.PrimaryButton(c.Key("vcom-install"), i18n.T("vcom.installBtn")).Background(u.Hex(accent)).
						Disabled(a.busy || !a.admin).Clicked() {
						perform(a, i18n.T("vcom.installing"), func() (bool, error) {
							return true, vcom.Install("")
						}, func(_ bool, err error) {
							if err != nil {
								a.setNotice(err.Error(), true)
								return
							}
							a.setNotice(i18n.T("vcom.installDone"), false)
							a.refreshVCom()
							a.refreshPorts()
						})
					}
					if u.Button(c.Key("vcom-install-local"), i18n.T("vcom.installLocalBtn")).Disabled(a.busy || !a.admin).Clicked() {
						a.installLocalVCom()
					}
					if u.Button(c.Key("vcom-open-dir"), i18n.T("vcom.openDirBtn")).Disabled(a.busy).Clicked() {
						if err := vcom.OpenDriversDir(); err != nil {
							a.setNotice(i18n.Tf("vcom.openDirFail", err.Error()), true)
						}
					}
					if u.Button(c.Key("vcom-refresh"), i18n.T("vcom.refreshBtn")).Disabled(a.busy).Clicked() {
						a.refreshVCom()
					}
					u.Spacer(c)
					if st.Installed {
						if u.Button(c.Key("vcom-uninstall"), i18n.T("vcom.uninstallBtn")).Disabled(a.busy || !a.admin).Clicked() {
							a.uninstallVCom()
						}
					}
				})
				if !a.admin {
					u.Text(c, i18n.T("vcom.adminTip")).FontSize(11).TextColor(u.Hex(warnAmber))
				}
			})

			// 创建虚拟串口对卡片
			sectionCard(c, i18n.T("vcom.createCardTitle"), func() {
				u.Row(c).FillWidth().Gap(8).AlignItems(u.Center).Children(func() {
					u.Text(c, i18n.T("vcom.portA")).FontSize(12).TextColor(u.Hex(muted))
					u.TextInput(c.Key("vcom-new-a"), &a.newPairA).Width(92).Placeholder("COM10")
					u.Text(c, "↔").FontSize(14).Bold().TextColor(u.Hex(accent))
					u.Text(c, i18n.T("vcom.portB")).FontSize(12).TextColor(u.Hex(muted))
					u.TextInput(c.Key("vcom-new-b"), &a.newPairB).Width(92).Placeholder("COM11")
					if u.PrimaryButton(c.Key("vcom-create"), i18n.T("vcom.createBtn")).Background(u.Hex(accent)).
						Disabled(a.busy || !a.admin || !st.Installed).Clicked() {
						pa, pb := a.newPairA, a.newPairB
						perform(a, i18n.Tf("vcom.creating", pa, pb), func() (bool, error) {
							return true, vcom.CreatePair(pa, pb)
						}, func(_ bool, err error) {
							if err != nil {
								a.setNotice(err.Error(), true)
								return
							}
							a.setNotice(i18n.Tf("vcom.created", pa, pb), false)
							a.refreshVCom()
							a.refreshPorts()
						})
					}
				})
				u.Text(c, i18n.T("vcom.createDesc")).FontSize(11).TextColor(u.Hex(muted))
			})

			// 已有串口对列表
			sectionCard(c, i18n.Tf("vcom.pairsTitle", len(st.Pairs)), func() {
				if !st.Installed {
					u.Text(c, i18n.T("vcom.pairsNeedInstall")).FontSize(12).TextColor(u.Hex(muted))
					return
				}
				if len(st.Pairs) == 0 {
					u.Text(c, i18n.T("vcom.pairsEmpty")).FontSize(12).TextColor(u.Hex(muted))
					return
				}
				for _, pair := range st.Pairs {
					pCopy := pair
					pk := fmt.Sprintf("vcom-pair-%d-", pCopy.Index)
					u.Row(c).FillWidth().Background(u.Hex(paper)).Border(1, u.Hex(border)).Radius(6).Padding(8, 12).Gap(10).AlignItems(u.Center).Children(func() {
						u.Text(c, fmt.Sprintf("#%d", pCopy.Index)).Width(28).FontSize(12).Bold().TextColor(u.Hex(muted))
						u.Row(c).Grow(1).AlignItems(u.Center).Gap(6).Children(func() {
							u.Text(c, pCopy.PortA).FontSize(14).Bold().TextColor(u.Hex(accent))
							u.Text(c, i18n.T("vcom.roleSim")).FontSize(12).TextColor(u.Hex(muted))
							u.Text(c, "↔").FontSize(14).Bold().TextColor(u.Hex(muted))
							u.Text(c, pCopy.PortB).FontSize(14).Bold().TextColor(u.Hex(okGreen))
							u.Text(c, i18n.T("vcom.roleApp")).FontSize(12).TextColor(u.Hex(muted))
							if pCopy.Standard {
								u.Text(c, i18n.T("vcom.badgeStd")).FontSize(10).TextColor(u.Hex(okGreen)).Background(u.Hex(okBg)).Radius(4).Padding(2, 6)
							} else {
								u.Text(c, i18n.T("vcom.badgeNonStd")).FontSize(10).Bold().TextColor(u.Hex(warnAmber)).Background(u.Hex(warnBg)).Radius(4).Padding(2, 6)
							}
						})
						if !pCopy.Standard {
							if u.Button(c.Key(pk+"fix"), i18n.T("vcom.fixStdBtn")).Disabled(a.busy || !a.admin).Clicked() {
								perform(a, i18n.Tf("vcom.fixingStd", pCopy.PortA, pCopy.PortB), func() (bool, error) {
									return true, vcom.ConvertPairToStandard(pCopy)
								}, func(_ bool, err error) {
									if err != nil {
										a.setNotice(err.Error(), true)
										return
									}
									a.setNotice(i18n.Tf("vcom.fixedStd", pCopy.PortA, pCopy.PortB), false)
									a.refreshVCom()
									a.refreshPorts()
								})
							}
						}
						if u.PrimaryButton(c.Key(pk+"use"), i18n.Tf("vcom.usePort", pCopy.PortA)).Background(u.Hex(accent)).Clicked() {
							a.selectedPort = pCopy.PortA
							a.tab = runTab
							a.refreshPorts()
							a.setNotice(i18n.Tf("vcom.selectedPair", pCopy.PortA, pCopy.PortB), false)
						}
						if u.Button(c.Key(pk+"del"), i18n.T("cfg.del")).Disabled(a.busy || !a.admin).Clicked() {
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
		Title:   i18n.T("vcom.pickInstaller"),
		Filters: []mygo.FileFilter{{Name: i18n.T("vcom.exeFilter"), Extensions: []string{"exe"}}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	target := paths[0]
	perform(a, i18n.T("vcom.installingLocal"), func() (bool, error) {
		return true, vcom.Install(target)
	}, func(_ bool, err error) {
		if err != nil {
			a.setNotice(err.Error(), true)
			return
		}
		a.setNotice(i18n.T("vcom.installDone"), false)
		a.refreshVCom()
		a.refreshPorts()
	})
}

func (a *App) uninstallVCom() {
	r, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.window, Title: i18n.T("vcom.uninstallTitle"), Type: mygo.MessageWarning,
		Message:       i18n.T("vcom.uninstallMsg"),
		Detail:        i18n.T("vcom.uninstallDetail"),
		Buttons:       []string{i18n.T("close.btnCancel"), i18n.T("vcom.confirmUninstall")},
		DefaultButton: 0, CancelButton: 0,
	})
	if err != nil || r.Button != 1 {
		return
	}
	perform(a, i18n.T("vcom.uninstalling"), func() (bool, error) {
		return true, vcom.Uninstall()
	}, func(_ bool, err error) {
		if err != nil {
			a.setNotice(err.Error(), true)
			return
		}
		a.setNotice(i18n.T("vcom.uninstalled"), false)
		a.refreshVCom()
		a.refreshPorts()
	})
}

func (a *App) removeVComPair(pair vcom.Pair) {
	r, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.window, Title: i18n.T("vcom.delPairTitle"), Type: mygo.MessageWarning,
		Message:       i18n.Tf("vcom.delPairMsg", pair.PortA, pair.PortB),
		Buttons:       []string{i18n.T("close.btnCancel"), i18n.T("cfg.confirmDelete")},
		DefaultButton: 0, CancelButton: 0,
	})
	if err != nil || r.Button != 1 {
		return
	}
	perform(a, i18n.Tf("vcom.deletingPair", pair.PortA, pair.PortB), func() (bool, error) {
		return true, vcom.RemovePair(pair.Index)
	}, func(_ bool, err error) {
		if err != nil {
			a.setNotice(err.Error(), true)
			return
		}
		a.setNotice(i18n.Tf("vcom.deletedPair", pair.PortA, pair.PortB), false)
		a.refreshVCom()
		a.refreshPorts()
	})
}
