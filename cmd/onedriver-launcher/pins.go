package main

import (
	"reflect"
	"syscall"

	"github.com/gotk3/gotk3/glib"
	"github.com/gotk3/gotk3/gtk"
	"github.com/jstaf/onedriver/ui"
	"github.com/jstaf/onedriver/ui/pins"
	"github.com/rs/zerolog/log"
)

// chooseFolderIn asks the user for a folder, starting in start.
func chooseFolderIn(title string, start string, parent gtk.IWindow) string {
	chooser, _ := gtk.FileChooserNativeDialogNew(title, parent,
		gtk.FILE_CHOOSER_ACTION_SELECT_FOLDER, "Select", "Cancel")
	chooser.SetCurrentFolder(start)
	if chooser.Run() == int(gtk.RESPONSE_ACCEPT) {
		return chooser.GetFilename()
	}
	return ""
}

// newPinsWindow shows the folders of one drive that are kept available offline.
func newPinsWindow(mount string) {
	window, _ := gtk.WindowNew(gtk.WINDOW_TOPLEVEL)
	window.SetDefaultSize(550, 350)

	header, _ := gtk.HeaderBarNew()
	header.SetShowCloseButton(true)
	header.SetTitle("Offline folders")
	header.SetSubtitle(ui.EscapeHome(mount))
	window.SetTitlebar(header)

	box, _ := gtk.BoxNew(gtk.ORIENTATION_VERTICAL, 0)
	window.Add(box)
	message, _ := gtk.LabelNew("")
	message.SetLineWrap(true)
	message.SetMarginTop(12)
	message.SetMarginBottom(12)
	message.SetMarginStart(12)
	message.SetMarginEnd(12)
	box.PackStart(message, false, false, 0)
	scroll, _ := gtk.ScrolledWindowNew(nil, nil)
	box.PackStart(scroll, true, true, 0)
	list, _ := gtk.ListBoxNew()
	list.SetSelectionMode(gtk.SELECTION_NONE)
	scroll.Add(list)

	// Reading the status can take a while, so it is done in the background and
	// the window is only updated from the GTK main loop.
	var shown []pins.Folder
	var rows []*gtk.ListBoxRow
	var refresh func()
	busy, closed, loaded := false, false, false

	show := func(folders []pins.Folder, err error) {
		if err != nil {
			message.SetText("Turn the drive on to manage its offline folders.")
		} else if len(folders) == 0 {
			message.SetText("No offline folders yet. Folders you add are downloaded " +
				"and kept up to date, so you can open them without a network.")
		} else {
			message.SetText("These folders can be opened without a network.")
		}
		if loaded && reflect.DeepEqual(folders, shown) {
			return
		}
		loaded, shown = true, folders
		for _, row := range rows {
			row.Destroy()
		}
		rows = nil
		for _, folder := range folders {
			folder := folder
			row, _ := gtk.ListBoxRowNew()
			line, _ := gtk.BoxNew(gtk.ORIENTATION_HORIZONTAL, 10)
			line.SetMarginStart(12)
			line.SetMarginEnd(12)
			line.SetMarginTop(6)
			line.SetMarginBottom(6)
			row.Add(line)

			text, _ := gtk.BoxNew(gtk.ORIENTATION_VERTICAL, 2)
			name, _ := gtk.LabelNew(folder.Name)
			name.SetXAlign(0)
			name.SetLineWrap(true)
			status, _ := gtk.LabelNew(folder.Status)
			status.SetXAlign(0)
			status.SetLineWrap(true)
			status.SetOpacity(0.7)
			text.PackStart(name, false, false, 0)
			text.PackStart(status, false, false, 0)
			line.PackStart(text, true, true, 0)

			remove, _ := gtk.ButtonNewWithLabel("Remove")
			remove.SetVAlign(gtk.ALIGN_CENTER)
			remove.SetTooltipText("Stop keeping this folder up to date. " +
				"Files already downloaded are not deleted.")
			remove.Connect("clicked", func() {
				if err := pins.Remove(folder.Path); err != nil {
					log.Error().Err(err).Str("path", folder.Path).Msg("Could not remove offline folder.")
					ui.Dialog("Could not remove the folder.", gtk.MESSAGE_ERROR, window)
				}
				refresh()
			})
			line.PackEnd(remove, false, false, 0)

			list.Insert(row, -1)
			row.ShowAll()
			rows = append(rows, row)
		}
	}

	refresh = func() {
		if busy || closed {
			return
		}
		busy = true
		go func() {
			folders, err := pins.List(mount)
			glib.IdleAdd(func() {
				busy = false
				if !closed {
					show(folders, err)
				}
			})
		}()
	}

	add, _ := gtk.ButtonNewWithLabel("Add folder")
	add.Connect("clicked", func() {
		if _, err := pins.List(mount); err != nil {
			ui.Dialog("Turn the drive on first.", gtk.MESSAGE_INFO, window)
			return
		}
		path := chooseFolderIn("Choose a folder to keep offline", mount, window)
		if path == "" {
			return
		}
		if !pins.Contains(mount, path) {
			ui.Dialog("Choose a folder inside this drive.", gtk.MESSAGE_ERROR, window)
			return
		}
		if err := pins.Add(path); err != nil {
			log.Error().Err(err).Str("path", path).Msg("Could not add offline folder.")
			message := "Could not add the folder."
			if err == syscall.EIO {
				message += " A new folder has to finish uploading first."
			}
			ui.Dialog(message, gtk.MESSAGE_ERROR, window)
		}
		refresh()
	})
	header.PackStart(add)

	window.Connect("destroy", func() { closed = true })
	glib.TimeoutAdd(2000, func() bool {
		refresh()
		return !closed
	})
	refresh()
	window.ShowAll()
}
