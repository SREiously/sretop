package main

import (
	"log"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var (
	app   *tview.Application
	frame *tview.Frame
)

func main() {

	if err := ensureConfigDir(); err != nil {
		panic(err)
	}

	app = tview.NewApplication()
	app.EnableMouse(true)

	customStyle := tcell.StyleDefault.Dim(true).Foreground(tcell.ColorWhite)

	frame = tview.NewFrame(tview.NewBox().SetBorder(true).SetBorderStyle(customStyle)).
		SetBorders(0, 0, 0, 0, 1, 1).
		AddText("[yellow::]-=[green::b]SRETop[yellow::B]=-[white::]", true, tview.AlignLeft, tcell.ColorGreen).
		AddText("[yellow::b]△ / ▽[white::B] Navigate, [yellow::b]⏎[white::B] Select, [yellow::b]c[white::B] Configure sources, [yellow::b]q[white::B] Quit/Exit", true, tview.AlignCenter, tcell.ColorWhite).
		AddText("[::b]Sources[::B] [New Relic]", true, tview.AlignRight, tcell.ColorWhite). // TODO: turn into dynamic list based on enabled sources
		AddText("SREiously 2025", false, tview.AlignLeft, tcell.ColorGray)

	frame.SetInputCapture(getInput)
	if err := app.SetRoot(frame, true).SetFocus(frame).Run(); err != nil {
		panic(err)
	}
}

func getInput(event *tcell.EventKey) *tcell.EventKey {
	switch event.Rune() {
	case 'c':
		showConfigModal()
		return nil
	case 'q':
		app.Stop()
		return nil
	}
	return event
}

func showConfigModal() {

	cfg, _ := readConfig()

	var nrKey string
	var nrEnabled bool
	for _, k := range cfg.Keys {
		if k.Name == "new_relic" {
			nrKey = k.Key
			nrEnabled = k.Enabled
			break
		}
	}

	nrCheckbox := tview.NewCheckbox().SetLabel("New Relic").SetChecked(nrEnabled)
	nrInput := tview.NewInputField().SetLabel("API Key").SetText(nrKey).SetFieldWidth(32)

	form := tview.NewForm().
		AddFormItem(nrCheckbox).
		AddFormItem(nrInput).
		AddButton("Save", func() {
			key := nrInput.GetText()
			enabled := nrCheckbox.IsChecked()

			updated := false
			for i := range cfg.Keys {
				if cfg.Keys[i].Name == "new_relic" {
					cfg.Keys[i].Key = key
					cfg.Keys[i].Enabled = enabled
					updated = true
					break
				}
			}
			if !updated {
				cfg.Keys = append(cfg.Keys, APIKey{
					Name:    "new_relic",
					Key:     key,
					Enabled: enabled,
				})
			}

			if err := writeConfig(cfg); err != nil {
				log.Fatalf("Problem writing config: %v", err)
			}
			app.SetRoot(frame, true).SetFocus(frame)
		}).
		AddButton("Cancel", func() {
			app.SetRoot(frame, true).SetFocus(frame)
		})

	form.SetBorder(true).SetTitle(" Configure sources ").SetTitleAlign(tview.AlignLeft)
	form.SetBackgroundColor(tcell.ColorDarkGreen)

	horizontal := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(form, 50, 1, true).
		AddItem(nil, 0, 1, false)

	modal := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(horizontal, 10, 1, true).
		AddItem(nil, 0, 1, false)

	app.SetRoot(modal, true).SetFocus(form)
}
