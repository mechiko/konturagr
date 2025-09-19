package gui

import (
	"fmt"
	"konturagr/reductor"
)

// должна выполнятся как gorutine
func (a *GuiApp) openFile(file string) {
	logerr := func(s string, err error) {
		if err != nil {
			a.Logger().Errorf("%s %s", s, err.Error())
			a.SendError(fmt.Sprintf("%s %s", s, err.Error()))
			a.stateStart <- struct{}{}
		}
	}
	// очистка лога на экране
	a.stateIsProcess <- true
	defer func() {
		a.stateIsProcess <- false
	}()
	model, err := GetModel()
	if err != nil {
		logerr("gui openFile", err)
		return
	}
	model.FileCSV = file
	err = reductor.Instance().SetModel(model, false)
	if err != nil {
		logerr("ошибка записи модели в редуктор:", err)
		return
	}
	a.logClear <- struct{}{}
	// устанавливаем состояни отображения gui
	a.stateSelectedFile <- model.FileCSV
}
