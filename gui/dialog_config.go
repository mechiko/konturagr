package gui

import (
	"konturagr/gui/dconfig"
	"konturagr/reductor"
)

func (a *GuiApp) onConfig() {
	model, _ := GetModel()
	data := dconfig.ConfigDialogData{
		PrefixSSCC:      "",
		PerPallet:       0,
		SsccStartNumber: 1,
	}
	dlg := dconfig.NewConfigDialog(&data)
	dlg.ShowModal()
	if data.Ok {
		if err := model.SyncToStore(a); err != nil {
			a.Logger().Errorf("диалог onConfig синхронизация модели %v", err)
		}
		err := reductor.Instance().SetModel(model, false)
		if err != nil {
			a.Logger().Errorf("dialog onConfig set reductor error %v", err)
		}
	}
}
