package gui

import (
	"fmt"
)

// кнопка Пуск
// запускать в отдельном поток от tk9
func (a *GuiApp) generate() {
	defer func() {
		a.stateIsProcess <- false
	}()
	a.stateIsProcess <- true

	model, err := GetModel()
	if err != nil {
		a.Logger().Errorf("gui generate %s", err.Error())
		a.SendError(fmt.Sprintf("gui generate %s", err.Error()))
		return
	}
	if err := model.SyncToStore(a); err != nil {
		a.Logger().Errorf("ошибка синхронизации модели в настройки программы %s", err.Error())
		a.SendError(fmt.Sprintf("ошибка синхронизации модели в настройки программы %s", err.Error()))
		return
	}

	// a.SendLog(fileName)
	// if a.DebugMode() {
	// 	utility.OpenFileInShell(fileName)
	// }
	a.stateFinish <- struct{}{}
}
