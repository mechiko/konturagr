package gui

import (
	"konturagr/domain"
	"konturagr/domain/models/application"
	"konturagr/reductor"

	tk "modernc.org/tk9.0"
)

func (a *GuiApp) makeBindings() {
	// tk.Bind(tk.App, "<Escape>", tk.Command(a.onQuitApp))
	// tk.Bind(tk.App, "<<ComboboxSelected>>", tk.Command(func() {
	// 	model, err := GetModel()
	// 	if err != nil {
	// 		a.Logger().Errorf("gui new get model %w", err)
	// 		return
	// 	}
	// 	model.Magazin = a.magazinCombo.Textvariable()
	// 	// a.magazinCombo.Configure(tk.Textvariable(model.Magazin))
	// 	if _, ok := model.Reestr[model.Magazin]; ok {
	// 		a.SendLog(fmt.Sprintf("выбран магазин %s", model.Magazin))
	// 		a.startButton.Configure(tk.State("enabled"))
	// 		reductor.Instance().SetModel(model, false)
	// 	} else {
	// 		a.startButton.Configure(tk.State("disabled"))
	// 	}
	// }))
	tk.Bind(a.gtin, "<KeyRelease>", tk.Command(func(e *tk.Event) {
		gtin := a.gtin.Textvariable()
		mdl, err := reductor.Instance().Model(domain.Application)
		if err != nil {
			a.Logger().Errorf("get model error: %v", err)
			return
		}
		model, ok := mdl.(*application.Application)
		if !ok {
			a.Logger().Errorf("bad type model application")
			return
		}
		model.Gtin = gtin
		reductor.Instance().SetModel(model, false)
	}))
}
