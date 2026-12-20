//go:build !android

package main

import (
	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
)

func buildDemoLanguageManager(defaultLocale string) *core.LanguageManager {
	if defaultLocale != "ru" && defaultLocale != "en" {
		defaultLocale = "en"
	}
	lm := core.NewLanguageManager(defaultLocale)
	demokit.RegisterBaseTranslations(lm)

	// Desktop-only keys (window, MenuBar, Toolbar, tooltips, platform tab, pprof formats).
	lm.Register("en", map[string]string{
		// Window & Shell
		"app.window_title":   "nativeForms — Widget Showcase & CPU/Memory Profiler",
		"app.second_title":   "nativeForms — Secondary Window",
		"shell.header_title": "nativeForms — Full Showcase: ColorPicker, CornerRadius, AutoSize, MenuBar, Tray & Profiler",
		"shell.btn_theme":    "Theme: Dark/Light (F2)",
		"shell.tip_theme":    "Switch color theme (SetTheme)",
		"shell.btn_selftest": "API Self-Test (F5)",
		"shell.tip_selftest": "Verify all widgets, ColorPicker, CornerRadius, AutoSize, i18n, MenuBar, and virtualization",
		"shell.btn_stress":   "Stress Test (F6)",
		"shell.tip_stress":   "Start/stop automated stress workload across all tabs for profiling",
		"shell.tip_lang":     "Switch UI language (F3) — LanguageManager & LocaleSizeMaxEnvelope",
		"shell.status_ready": "Status: Ready. Press F2 for theme, F3 for language (EN/RU), F5 for self-test, or F6 for stress test.",

		// MenuBar
		"menu.file":             "File",
		"menu.file.new_tab":     "New Dynamic Tab",
		"menu.file.open":        "Open File (OpenFile)...",
		"menu.file.save_heap":   "Save Heap Profile (heap.pprof)",
		"menu.file.quit":        "Quit",
		"menu.edit":             "Edit",
		"menu.edit.undo":        "Undo (CodeEditor Undo)",
		"menu.edit.redo":        "Redo (CodeEditor Redo)",
		"menu.edit.copy":        "Copy Sample Text to Clipboard",
		"menu.view":             "View",
		"menu.view.theme":       "Toggle Theme (Dark / Light)",
		"menu.view.lang":        "Switch Language (EN / RU)",
		"menu.view.frameless":   "Toggle Control Borders (SetFrameless)",
		"menu.view.rounded":     "Toggle Corner Radius (0px / 10px)",
		"menu.view.autosize":    "Auto-Size Controls to Text (SetAutoSize)",
		"menu.view.scale_100":   "DPI Scale 1.0x",
		"menu.view.scale_125":   "DPI Scale 1.25x",
		"menu.view.scale_150":   "DPI Scale 1.5x",
		"menu.view.scale_200":   "DPI Scale 2.0x",
		"menu.window":           "Window & Tray",
		"menu.window.frameless": "Frameless OS Window (Window.SetFrameless)",
		"menu.window.controls":  "Show/Hide OS Window Buttons (SetWindowControls)",
		"menu.window.minimize":  "Minimize Window (Minimize)",
		"menu.window.maximize":  "Maximize / Zoom Window (Maximize)",
		"menu.window.tray":      "Toggle System Tray Icon (SetTray)",
		"menu.window.second":    "Toggle Secondary Window (App.NewWindow)",
		"menu.tools":            "Tools",
		"menu.tools.selftest":   "Run API Self-Test",
		"menu.tools.stress":     "Toggle Stress Test",
		"menu.tools.gc":         "Run runtime.GC()",

		// Desktop-specific Tab
		"tab.popups": "4. Popups, Tray, Window & OS",

		// Tab 1: Desktop-specific sections, toolbar & tooltips
		"ctrl.sec_left":        "Core Controls, Toolbar, SpinBox, SegmentedControl & Accordion",
		"ctrl.sec_right":       "ColorPicker Widget (HSV/Alpha/Presets + Popup), Localized Forms & Graphics",
		"tb.click":             "+1 Click",
		"tb.tip_click":         "Increment click counter",
		"tb.indeterminate":     "Indeterminate",
		"tb.tip_indeterminate": "Toggle indeterminate state on Checkbox and ProgressBar",
		"tb.selftest":          "Self-Test",
		"tb.tip_selftest":      "Run widget self-test suite (F5)",
		"tb.theme":             "Theme",
		"tb.tip_theme":         "Switch Dark / Light theme (F2)",
		"tb.lang":              "EN/RU",
		"tb.tip_lang":          "Switch UI language (F3)",
		"ctrl.tip_counter":     "Button with icon and tab Dirty-state tracking",
		"ctrl.tip_badge":       "Compact Badge indicator with AutoSize",
		"ctrl.tip_spinbox":     "SpinBox: −/+ buttons, mouse wheel, Up/Down/PageUp/PageDown/Home/End keys",
		"ctrl.tip_segmented":   "SegmentedControl: horizontal mode switcher with icons and arrow-key navigation",
		"ctrl.tip_autosize_btn": "Click to cycle text length and trigger automatic size fitting (SizeToText / AutoSize)",
		"ctrl.tip_combo":       "Scrollable ComboBox (16 items, MaxVisibleItems=8)",
		"ctrl.tip_colorpicker": "Interactive ColorPicker: Saturation/Value square, Hue & Alpha bars, presets, and Hex copy/paste (Ctrl+C / Ctrl+V)",
		"form.lbl_popup_color": "Color (Popup):",
		"form.tip_popup_color": "Compact ColorPicker: opens popup HSV picker on click or Enter/Space",
		"form.a11y_digits":     "Accepts only digits 0-9",

		// Tab 3: Desktop-specific virtual labels & output panel
		"virt.btn_log":    "Append 100 Lines to OutputPanel",
		"virt.lbl_tree":   "VirtualTree (Right-Click for context menu):",
		"virt.lbl_list":   "VirtualList (Right-Click for context menu):",
		"virt.lbl_stack":  "VirtualStack (StackModel + StackModelUpdater):",
		"virt.lbl_table":  "VirtualTable (2D Scroll + Right-Click menu):",
		"virt.lbl_output": "OutputPanel (streaming log with Right-Click menu):",
		"virt.btn_clear":  "Clear",
		"virt.init_log":   "=== OutputPanel initialization complete ===\n",

		// Tab 4: Popups, System Tray, Window & Platform
		"plat.sec_popups":       "Overlays: Dialog, ContextMenu, OpenMenu, UnfocusedPopup, Tooltip, Notifications",
		"plat.btn_modal":        "Open Modal Dialog (OpenDialog / NewDialog)",
		"plat.btn_ctx_menu":     "OpenContextMenu",
		"plat.btn_anchored":     "OpenMenu (Anchored)",
		"plat.btn_unfocused":    "OpenUnfocusedPopup (Inspector)",
		"plat.btn_tooltip":      "ShowTooltip",
		"plat.btn_notify":       "Notify / ShowMessage",
		"plat.notify_fmt":       "Toast notification (%f sec)",
		"plat.btn_suspend":      "Suspend / Restore Notifications",
		"plat.btn_tab_open":     "Tabs.Open (New Tab)",
		"plat.btn_tab_move":     "Tabs.Move (Move Tab)",
		"plat.sec_tray":         "System Tray (App.SetTray) & OS Window Frame/Controls (Window)",
		"plat.tgl_tray":         "System tray / macOS menu bar icon (App.SetTray / RemoveTray)",
		"plat.tgl_win_frame":    "Disable standard OS window frame & titlebar (Window.SetFrameless)",
		"plat.tgl_win_controls": "Show standard OS window control buttons (Window.SetWindowControls)",
		"plat.btn_hide_show":    "Hide() for 1s -> Show()",
		"plat.btn_second_win":   "Secondary Window (NewWindow)",
		"plat.sub_title":        "Secondary Window (MultipleWindows / App.NewWindow)",
		"plat.sub_info":         "Each window runs its own independent core.Manager, focus state, language bindings, and Frameless mode.",
		"plat.sub_btn_frame":    "Toggle Frameless Mode (SetFrameless)",
		"plat.sub_btn_close":    "Close Secondary Window",
		"plat.sec_policy":       "Window Close Policy (OnCloseRequest), Accessibility & Clipboard",
		"plat.pol_quit":         "OnCloseRequest: platform.QuitApp (quit application)",
		"plat.pol_hide":         "OnCloseRequest: platform.HideWindow (minimize to system tray)",
		"plat.pol_cancel":       "OnCloseRequest: platform.CancelClose (prevent closing)",
		"plat.btn_a11y":         "Capture AccessibilitySnapshot + PerformAccessibilityAction",
		"plat.btn_copy":         "Copy to Clipboard (SetClipboardText)",
		"plat.btn_paste":        "Paste from Clipboard (ClipboardText)",
		"plat.cap_headless":     "Capabilities: Headless Software Renderer (no native OS window)",
		"plat.tray_show":        "Show Main Window",
		"plat.tray_hide":        "Hide Main Window (Hide)",
		"plat.tray_theme":       "Toggle Dark/Light Theme",
		"plat.tray_lang":        "Switch Language (EN / RU)",
		"plat.tray_selftest":    "Run API Self-Test",
		"plat.tray_quit":        "Quit Application",

		// Tab 5: Desktop profiler buttons & format strings
		"prof.btn_heap":   "Save Heap Profile (heap.pprof)",
		"prof.btn_allocs": "Save Allocs/Goroutine Profile",
		"prof.card1_fmt": "Frames: %d | Backend: %s\n" +
			"Size: %dx%d (Damage: %d px)\n" +
			"Build: %v (avg %v, max %v)\n" +
			"Layout: %v (max %v)\n" +
			"Paint: %v (max %v)\n" +
			"TextLayout: %v | Raster: %v\n" +
			"Upload: %v | Present: %v\n" +
			"Commands: %d | Masks: %d | Images: %d\n" +
			"Glyphs: %d | TextRunes: %d\n" +
			"Batches: %d | Vertices: %d | Uploads: %d (%s)",
		"prof.card2_fmt": "HeapAlloc (live heap): %s\n" +
			"HeapInuse: %s | HeapIdle: %s\n" +
			"HeapSys: %s | TotalSys: %s\n" +
			"HeapObjects: %d\n" +
			"TotalAlloc (cumulative): %s\n" +
			"Mallocs: %d | Frees: %d\n" +
			"GC Cycles (NumGC): %d\n" +
			"Goroutines: %d | GOMAXPROCS: %d\n" +
			"Frame Allocs: %s (%d obj)\n" +
			"Cumulative Frame Allocs: %s (%d obj)",
		"prof.card3_fmt": "Glyph Mask Cache: %s (%d glyphs)\n" +
			"Text Layout Cache: %s (%d lines)\n" +
			"Layout Hits: %d | Misses: %d (%.1f%%)\n" +
			"Last Frame: +%d hits / +%d misses\n" +
			"Stress Mode Active: %v\n" +
			"Stress Steps: %d\n" +
			"DisplayScale: %.2fx | Locale: %s\n" +
			"Profiling Tips:\n" +
			"  go tool pprof -http=:8080 cpu.pprof\n" +
			"  go tool pprof -http=:8080 mem.pprof\n",
		"selftest.done_fmt": "Self-test complete: %d PASS, %d FAIL",
	})

	lm.Register("ru", map[string]string{
		// Window & Shell
		"app.window_title":   "nativeForms — Демо виджетов и Профилировщик CPU/Памяти",
		"app.second_title":   "nativeForms — Второе окно",
		"shell.header_title": "nativeForms — Полное демо: ColorPicker, Скругления, Авторазмер, MenuBar, Трей и Профилировщик",
		"shell.btn_theme":    "Тема: Dark/Light (F2)",
		"shell.tip_theme":    "Переключить цветовую тему (SetTheme)",
		"shell.btn_selftest": "Авто-тест API (F5)",
		"shell.tip_selftest": "Проверить корректность всех виджетов, ColorPicker, скруглений, авторазмера, i18n, MenuBar и виртуализации",
		"shell.btn_stress":   "Стресс-тест (F6)",
		"shell.tip_stress":   "Запустить/остановить автоматическую нагрузку на все вкладки для профилирования",
		"shell.tip_lang":     "Переключить язык интерфейса (F3) — LanguageManager и LocaleSizeMaxEnvelope",
		"shell.status_ready": "Status: Готово. Нажмите F2 для смены темы, F3 для смены языка (EN/RU), F5 для самопроверки или F6 для стресс-теста.",

		// MenuBar
		"menu.file":             "Файл",
		"menu.file.new_tab":     "Новая динамическая вкладка",
		"menu.file.open":        "Открыть файл (OpenFile)...",
		"menu.file.save_heap":   "Сохранить Heap Profile (heap.pprof)",
		"menu.file.quit":        "Выход",
		"menu.edit":             "Правка",
		"menu.edit.undo":        "Отменить (CodeEditor Undo)",
		"menu.edit.redo":        "Повторить (CodeEditor Redo)",
		"menu.edit.copy":        "Скопировать тестовую строку в буфер",
		"menu.view":             "Вид",
		"menu.view.theme":       "Переключить тему (Dark / Light)",
		"menu.view.lang":        "Переключить язык (EN / RU)",
		"menu.view.frameless":   "Переключить рамки контролов (SetFrameless)",
		"menu.view.rounded":     "Переключить скругление углов (0px / 10px)",
		"menu.view.autosize":    "Авторазмер элементов под текст (SetAutoSize)",
		"menu.view.scale_100":   "Масштаб DPI 1.0x",
		"menu.view.scale_125":   "Масштаб DPI 1.25x",
		"menu.view.scale_150":   "Масштаб DPI 1.5x",
		"menu.view.scale_200":   "Масштаб DPI 2.0x",
		"menu.window":           "Окно и Трей",
		"menu.window.frameless": "Окно без стандартной рамки ОС (Window.SetFrameless)",
		"menu.window.controls":  "Показать/скрыть кнопки окна ОС (SetWindowControls)",
		"menu.window.minimize":  "Свернуть окно (Minimize)",
		"menu.window.maximize":  "Развернуть / Zoom (Maximize)",
		"menu.window.tray":      "Включить/выключить иконку в системном трее (SetTray)",
		"menu.window.second":    "Открыть/закрыть дополнительное окно (App.NewWindow)",
		"menu.tools":            "Инструменты",
		"menu.tools.selftest":   "Запустить самопроверку API",
		"menu.tools.stress":     "Стресс-тест вкл/выкл",
		"menu.tools.gc":         "Выполнить runtime.GC()",

		// Desktop-specific Tab
		"tab.popups": "4. Попапы, Трей, Окно и ОС",

		// Tab 1: Desktop-specific sections, toolbar & tooltips
		"ctrl.sec_left":        "Базовые контролы, Toolbar, SpinBox, SegmentedControl и Accordion",
		"ctrl.sec_right":       "Виджет ColorPicker (HSV/Alpha/Presets + Popup), Локализованные Формы и Графика",
		"tb.click":             "+1 Клик",
		"tb.tip_click":         "Увеличить счётчик кликов",
		"tb.indeterminate":     "Indeterminate",
		"tb.tip_indeterminate": "Переключить неопределённое состояние Checkbox и ProgressBar",
		"tb.selftest":          "Самопроверка",
		"tb.tip_selftest":      "Запустить проверку всех виджетов (F5)",
		"tb.theme":             "Тема",
		"tb.tip_theme":         "Переключить Dark / Light тему (F2)",
		"tb.lang":              "EN/RU",
		"tb.tip_lang":          "Переключить язык интерфейса (F3)",
		"ctrl.tip_counter":     "Кнопка с иконкой и отслеживанием состояния Dirty на вкладке",
		"ctrl.tip_badge":       "Компактный индикатор Badge с авторазмером",
		"ctrl.tip_spinbox":     "SpinBox: кнопки −/+, колесо мыши, клавиши Up/Down/PageUp/PageDown/Home/End",
		"ctrl.tip_segmented":   "SegmentedControl: горизонтальный переключатель режимов с иконками и навигацией стрелками",
		"ctrl.tip_autosize_btn": "Нажмите, чтобы изменить длину текста и выполнить автоматический подгон размера (SizeToText / AutoSize)",
		"ctrl.tip_combo":       "ComboBox с прокруткой (16 элементов, MaxVisibleItems=8)",
		"ctrl.tip_colorpicker": "Интерактивный ColorPicker: квадрат Saturation/Value, полосы Hue и Alpha, пресеты и копирование Hex (Ctrl+C / Ctrl+V)",
		"form.lbl_popup_color": "Цвет (Popup):",
		"form.tip_popup_color": "Компактный ColorPicker: открывает всплывающий HSV-пикер по клику или Enter/Space",
		"form.a11y_digits":     "Принимает только цифры 0-9",

		// Tab 3: Desktop-specific virtual labels & output panel
		"virt.btn_log":    "Добавить 100 строк в OutputPanel",
		"virt.lbl_tree":   "VirtualTree (ПКМ для контекстного меню):",
		"virt.lbl_list":   "VirtualList (ПКМ для контекстного меню):",
		"virt.lbl_stack":  "VirtualStack (StackModel + StackModelUpdater):",
		"virt.lbl_table":  "VirtualTable (2D Scroll + ПКМ меню):",
		"virt.lbl_output": "OutputPanel (потоковый лог с ПКМ меню):",
		"virt.btn_clear":  "Очистить (Clear)",
		"virt.init_log":   "=== Инициализация OutputPanel завершена ===\n",

		// Tab 4: Popups, System Tray, Window & Platform
		"plat.sec_popups":       "Оверлеи: Dialog, ContextMenu, OpenMenu, UnfocusedPopup, Tooltip, Notifications",
		"plat.btn_modal":        "Открыть модальный диалог (OpenDialog / NewDialog)",
		"plat.btn_ctx_menu":     "OpenContextMenu",
		"plat.btn_anchored":     "OpenMenu (у кнопки)",
		"plat.btn_unfocused":    "OpenUnfocusedPopup (инспектор)",
		"plat.btn_tooltip":      "ShowTooltip",
		"plat.btn_notify":       "Notify / ShowMessage",
		"plat.notify_fmt":       "Тост-уведомление (%f сек)",
		"plat.btn_suspend":      "Suspend / Restore Notifications",
		"plat.btn_tab_open":     "Tabs.Open (новая вкладка)",
		"plat.btn_tab_move":     "Tabs.Move (сдвинуть вкладку)",
		"plat.sec_tray":         "Системный трей (App.SetTray) и Управление рамкой/кнопками окна (Window)",
		"plat.tgl_tray":         "Иконка в системном трее / строке меню macOS (App.SetTray / RemoveTray)",
		"plat.tgl_win_frame":    "Отключить стандартную рамку и заголовок окна ОС (Window.SetFrameless)",
		"plat.tgl_win_controls": "Показывать стандартные кнопки управления окном (Window.SetWindowControls)",
		"plat.btn_hide_show":    "Hide() на 1 сек -> Show()",
		"plat.btn_second_win":   "Второе окно (NewWindow)",
		"plat.sub_title":        "Дополнительное окно (MultipleWindows / App.NewWindow)",
		"plat.sub_info":         "У каждого окна собственный core.Manager, независимый фокус, привязки языка и поддержка Frameless-режима.",
		"plat.sub_btn_frame":    "Переключить рамку этого окна (SetFrameless)",
		"plat.sub_btn_close":    "Закрыть дополнительное окно",
		"plat.sec_policy":       "Политика закрытия окна (OnCloseRequest), Accessibility и Буфер обмена",
		"plat.pol_quit":         "OnCloseRequest: platform.QuitApp (завершить приложение)",
		"plat.pol_hide":         "OnCloseRequest: platform.HideWindow (свернуть в системный трей)",
		"plat.pol_cancel":       "OnCloseRequest: platform.CancelClose (заблокировать закрытие)",
		"plat.btn_a11y":         "Снимок AccessibilitySnapshot + PerformAccessibilityAction",
		"plat.btn_copy":         "В буфер (SetClipboardText)",
		"plat.btn_paste":        "Из буфера (ClipboardText)",
		"plat.cap_headless":     "Capabilities: Headless Software Renderer (без нативного окна ОС)",
		"plat.tray_show":        "Показать главное окно",
		"plat.tray_hide":        "Скрыть главное окно (Hide)",
		"plat.tray_theme":       "Переключить тему Dark/Light",
		"plat.tray_lang":        "Переключить язык (EN / RU)",
		"plat.tray_selftest":    "Запустить самопроверку API",
		"plat.tray_quit":        "Выход из приложения",

		// Tab 5: Desktop profiler buttons & format strings
		"prof.btn_heap":   "Сохранить Heap Profile (heap.pprof)",
		"prof.btn_allocs": "Сохранить Allocs/Goroutine Profile",
		"prof.card1_fmt": "Кадров: %d | Backend: %s\n" +
			"Размер: %dx%d (Damage: %d px)\n" +
			"Build: %v (avg %v, max %v)\n" +
			"Layout: %v (max %v)\n" +
			"Paint: %v (max %v)\n" +
			"TextLayout: %v | Raster: %v\n" +
			"Upload: %v | Present: %v\n" +
			"Commands: %d | Masks: %d | Images: %d\n" +
			"Glyphs: %d | TextRunes: %d\n" +
			"Batches: %d | Vertices: %d | Uploads: %d (%s)",
		"prof.card2_fmt": "HeapAlloc (живая куча): %s\n" +
			"HeapInuse: %s | HeapIdle: %s\n" +
			"HeapSys: %s | TotalSys: %s\n" +
			"HeapObjects: %d\n" +
			"TotalAlloc (за всё время): %s\n" +
			"Mallocs: %d | Frees: %d\n" +
			"Циклов GC (NumGC): %d\n" +
			"Горутин: %d | GOMAXPROCS: %d\n" +
			"Аллокации кадра: %s (%d obj)\n" +
			"Сумма аллокаций кадров: %s (%d obj)",
		"prof.card3_fmt": "Glyph Mask Cache: %s (%d глифов)\n" +
			"Text Layout Cache: %s (%d строк)\n" +
			"Layout Hits: %d | Misses: %d (%.1f%%)\n" +
			"За последний кадр: +%d hits / +%d misses\n" +
			"Стресс-режим активен: %v\n" +
			"Шагов стресс-теста: %d\n" +
			"Масштаб (DisplayScale): %.2fx | Язык: %s\n" +
			"Совет по профилированию:\n" +
			"  go tool pprof -http=:8080 cpu.pprof\n" +
			"  go tool pprof -http=:8080 mem.pprof\n",
		"selftest.done_fmt": "Самопроверка завершена: %d PASS, %d FAIL",
	})

	return lm
}
