package demokit

import "github.com/banditmoscow1337/nativeforms/core"

// RegisterBaseTranslations registers the shared EN/RU translation catalog used
// by both desktop (cmd/demo) and Android (cmd/android-demo/mobile) demos.
// Host demos call this first and then register platform-specific keys or
// compact label overrides on top.
func RegisterBaseTranslations(lm *core.LanguageManager) {
	if lm == nil {
		return
	}
	lm.SetFallback("en")

	lm.Register("en", map[string]string{
		// Tabs
		"tab.controls":  "1. Widgets & Forms",
		"tab.editor":    "2. CodeEditor & Text",
		"tab.virtual":   "3. Virtualization & Logs",
		"tab.profiler":  "5. CPU/RAM Profiler",
		"tab.dyn_title": "Tab %s",
		"tab.dyn_info":  "Dynamic tab %s (drag header to reorder or close with ×)",
		"tab.dyn_dirty": "Mark Tab Modified (SetDirty)",
		"tab.dyn_lock":  "Toggle Close Lock (SetNonClosable)",

		// Controls
		"ctrl.btn_counter":       "Click counter: %d",
		"ctrl.badge_clicks":      "Clicks: %d",
		"ctrl.compact_btn":       "Compact",
		"ctrl.spinbox":           "Numeric field (SpinBox):",
		"ctrl.sep_geometry":      "Geometry, Corner Radius & AutoSize",
		"ctrl.slider_radius":     "Control corner radius (SetCornerRadius)",
		"ctrl.tgl_autosize":      "Auto-size controls to fit text (SetAutoSize)",
		"ctrl.autosize_0":        "OK",
		"ctrl.autosize_1":        "Short text (SizeToText)",
		"ctrl.autosize_2":        "Button automatically expands and shrinks to fit its current localized text!",
		"ctrl.autosize_init":     "AutoSize badge: step #2 (auto-width to text)",
		"ctrl.autosize_fmt":      "AutoSize badge: step #%d (%.0fx%.0f px)",
		"ctrl.tgl_frameless":     "Disable standard control borders/background (SetFrameless)",
		"ctrl.tgl_gamenav":       "Gamepad / keyboard navigation mode (SetGameNavigation)",
		"ctrl.chk_enable":        "Enable form controls (SetEnabled / Indeterminate)",
		"ctrl.tgl_indeterminate": "Indeterminate mode (Checkbox + ProgressBar)",
		"ctrl.combo_opt_fmt":     "Option #%02d — DisplayScale %.3fx",
		"ctrl.slider_step":       "Progress (5% step)",
		"ctrl.slider_wave":       "Canvas wave phase (continuous)",
		"ctrl.colorpicker":       "Accent color (ColorPicker HSV + Alpha):",
		"ctrl.compact_picker":    "Pick color",
		"ctrl.acc_1_title":       "1. Help & Quick Links (Collapsible + Hyperlink)",
		"ctrl.acc_1_body":        "Accordion Section #1: supports keyboard (Enter/Space/Left/Right) and SingleOpen mode.",
		"ctrl.acc_link":          "Open nativeForms documentation (github.com/banditmoscow1337/nativeForms)",
		"ctrl.acc_2_title":       "2. Additional Accordion Container Details",
		"ctrl.acc_2_body":        "Accordion Section #2: expanding this section automatically collapses the first one.",
		"ctrl.btn_swap_img":      "ImageResource.Replace / SetFilter",
		"ctrl.btn_scroll_top":    "ScrollIntoView (to counter)",
		"ctrl.overflow_lbl":      "Long text clipping check (Font 24px): this label stays strictly inside its widget bounds at any size",
		"ctrl.overflow_btn":      "Button with a very long label (22px) that clips cleanly inside the button border",

		// Forms
		"form.lbl_autofield": "Auto-size input:",
		"form.val_autofield": "Type here — field grows!",
		"form.ph_autofield":  "AutoSize...",
		"form.lbl_digits":    "Digits only:",
		"form.ph_digits":     "Enter number...",
		"form.lbl_password":  "Password:",
		"form.ph_password":   "Password...",
		"form.lbl_readonly":  "Read-only:",
		"form.val_readonly":  "ReadOnly TextField (cannot be modified)",
		"form.val_notes":     "Multiline TextArea (Undo/Redo, word selection, soft wrap).\nSecond line with UTF-8 & Cyrillic symbols: № € ₽ — \"test\".",

		// CodeEditor & OutputPanel
		"ed.btn_undo":       "Undo",
		"ed.btn_redo":       "Redo",
		"ed.btn_ctx":        "Context Menu (Right-Click / Shift+F10)",
		"ed.btn_gotodef":    "Go to Definition (F12)",
		"ed.btn_compl":      "Autocomplete",
		"ed.btn_bp":         "Breakpoint (Line 17)",
		"ed.btn_tokens":     "LSP Tokens",
		"ed.btn_5k":         "5,000 Lines",
		"ed.compl_disabled": "Unavailable suggestion (Disabled)",
		"ed.info_fmt":       "Document v%d | Lines: %d | Caret: L%d:C%d (symbol: %s) | Visible: [%d..%d) | Breakpoints: %v | Right-Click / Shift+F10 — context menu",
		"ed.lbl_output":     "OutputPanel (Streaming Log)",
		"ed.btn_log":        "Append 100 Lines to OutputPanel",
		"ed.btn_clear":      "Clear",
		"ed.init_log":       "=== OutputPanel initialization complete ===\n",

		// Virtualized Views
		"virt.btn_1k":     "1,000 rows",
		"virt.btn_10k":    "10,000 rows",
		"virt.btn_50k":    "50,000 rows",
		"virt.btn_expand": "Expand / Collapse Tree",

		// Popups, Clipboard & A11y
		"popup.dlg_title":       "Modal Dialog Verification (RoleDialog)",
		"popup.dlg_body":        "A modal dialog blocks outside clicks and focuses nested action buttons. Press Escape or click a button below to close.",
		"popup.dlg_confirm":     "Confirm",
		"popup.dlg_cancel":      "Cancel",
		"popup.dlg_confirmed":   "Modal dialog confirmed",
		"popup.sheet_body":      "Custom BottomSheet with drag handle. Swipe down >=64dp or press system Back to close.",
		"popup.ctx_notify":      "Show Notification",
		"popup.ctx_notify_msg":  "Menu action triggered!",
		"popup.ctx_newtab":      "Open New Tab",
		"popup.ctx_checked":     "Checked Item (Checked)",
		"popup.ctx_disabled":    "Disabled Item (Disabled)",
		"popup.ctx_clear":       "Clear Notifications",
		"popup.anc_item1":       "Anchored Menu Item #1",
		"popup.anc_item2":       "Anchored Menu Item #2",
		"popup.unfocused_body":  "Floating popup that keeps input focus on the owner widget (OpenUnfocusedPopup)",
		"popup.unfocused_close": "Close Popup",
		"popup.tooltip_text":    "Passive tooltip (passes pointer clicks through)",
		"popup.a11y_hint":       "Click \"Capture AccessibilitySnapshot\" to inspect the accessibility tree.",
		"popup.a11y_fmt":        "AccessibilityTree: roots=%d, nodes=%d, focused ID=%d | Button=%d, TextField=%d, Slider=%d, Menu=%d | PerformAction(Slider++): %v",
		"popup.clip_init":       "UTF-8 clipboard test text (press Ctrl+K inside this field to clear)",

		// Profiler
		"prof.title":       "CPU & Memory Profiling (FrameObserver, runtime/metrics, pprof, FontContext Cache)",
		"prof.tgl_allocs":  "Track per-frame allocations (FrameObserverOptions.TrackAllocations)",
		"prof.tgl_stress":  "Automated stress workload generator (Stress Monkey)",
		"prof.btn_gc":      "Force GC + FreeOSMemory",
		"prof.btn_reset":   "Reset Peak Frame Metrics",
		"prof.card1_title": "Frame & Renderer Timings (FrameSample)",
		"prof.card2_title": "Memory & GC (runtime/metrics — 0 STW)",
		"prof.card3_title": "Font Cache & Stress Test (FontContext)",
	})

	lm.Register("ru", map[string]string{
		// Tabs
		"tab.controls":  "1. Виджеты и Формы",
		"tab.editor":    "2. CodeEditor и Текст",
		"tab.virtual":   "3. Виртуализация и Логи",
		"tab.profiler":  "5. Профилирование CPU/RAM",
		"tab.dyn_title": "Вкладка %s",
		"tab.dyn_info":  "Динамическая вкладка %s (можно перетаскивать заголовок или закрыть крестиком ×)",
		"tab.dyn_dirty": "Пометить вкладку изменённой (SetDirty)",
		"tab.dyn_lock":  "Переключить запрет закрытия (SetNonClosable)",

		// Controls
		"ctrl.btn_counter":       "Счётчик кликов: %d",
		"ctrl.badge_clicks":      "Кликов: %d",
		"ctrl.compact_btn":       "Компакт",
		"ctrl.spinbox":           "Числовое поле (SpinBox):",
		"ctrl.sep_geometry":      "Геометрия, Скругления и Авторазмер",
		"ctrl.slider_radius":     "Радиус скругления элементов (SetCornerRadius)",
		"ctrl.tgl_autosize":      "Авторазмер контролов под размер текста (SetAutoSize)",
		"ctrl.autosize_0":        "OK",
		"ctrl.autosize_1":        "Короткий текст (SizeToText)",
		"ctrl.autosize_2":        "Кнопка автоматически расширяется и сжимается строго под длину своего текста!",
		"ctrl.autosize_init":     "Бейдж авторазмера: шаг #2 (авто-ширина под текст)",
		"ctrl.autosize_fmt":      "Бейдж авторазмера: шаг #%d (%.0fx%.0f px)",
		"ctrl.tgl_frameless":     "Отключить стандартные рамки/фон контролов (SetFrameless)",
		"ctrl.tgl_gamenav":       "Режим геймпад/клавиатурной навигации (SetGameNavigation)",
		"ctrl.chk_enable":        "Активировать контролы формы (SetEnabled / Indeterminate)",
		"ctrl.tgl_indeterminate": "Режим Indeterminate (Checkbox + ProgressBar)",
		"ctrl.combo_opt_fmt":     "Опция #%02d — DisplayScale %.3fx",
		"ctrl.slider_step":       "Прогресс (шаг 5%)",
		"ctrl.slider_wave":       "Фаза волны Canvas (непрерывный)",
		"ctrl.colorpicker":       "Акцентный цвет (ColorPicker HSV + Alpha):",
		"ctrl.compact_picker":    "Выбрать цвет",
		"ctrl.acc_1_title":       "1. Справка и быстрые ссылки (Collapsible + Hyperlink)",
		"ctrl.acc_1_body":        "Секция Accordion #1: поддерживает клавиатуру (Enter/Space/Left/Right) и режим SingleOpen.",
		"ctrl.acc_link":          "Открыть документацию nativeForms (github.com/banditmoscow1337/nativeForms)",
		"ctrl.acc_2_title":       "2. Дополнительные сведения о контейнере Accordion",
		"ctrl.acc_2_body":        "Секция Accordion #2: при открытии этой секции первая автоматически сворачивается.",
		"ctrl.btn_swap_img":      "ImageResource.Replace / SetFilter",
		"ctrl.btn_scroll_top":    "ScrollIntoView (к счётчику)",
		"ctrl.overflow_lbl":      "Проверка обрезки длинного текста (Font 24px): этот текст гарантированно не выходит за границы виджета при любом размере",
		"ctrl.overflow_btn":      "Кнопка с очень длинным текстом (22px), который аккуратно обрезается внутри границ кнопки",

		// Forms
		"form.lbl_autofield": "Авто-поле ввода:",
		"form.val_autofield": "Наберите текст — поле растет!",
		"form.ph_autofield":  "Авторазмер...",
		"form.lbl_digits":    "Только цифры:",
		"form.ph_digits":     "Введите число...",
		"form.lbl_password":  "Пароль (Password):",
		"form.ph_password":   "Пароль...",
		"form.lbl_readonly":  "Только чтение:",
		"form.val_readonly":  "ReadOnly TextField (нельзя изменить)",
		"form.val_notes":     "Многострочное поле TextArea (Undo/Redo, выделение слов, автоперенос).\nВторая строка с кириллицей и UTF-8 символами: № € ₽ — «тест».",

		// CodeEditor & OutputPanel
		"ed.btn_undo":       "Undo",
		"ed.btn_redo":       "Redo",
		"ed.btn_ctx":        "Контекстное меню (ПКМ / Shift+F10)",
		"ed.btn_gotodef":    "Go to Definition (F12)",
		"ed.btn_compl":      "Автодополнение",
		"ed.btn_bp":         "Breakpoint (Line 17)",
		"ed.btn_tokens":     "LSP Tokens",
		"ed.btn_5k":         "5 000 строк",
		"ed.compl_disabled": "Недоступное предложение (Disabled)",
		"ed.info_fmt":       "Документ v%d | Строк: %d | Каретка: L%d:C%d (символ: %s) | Видимые: [%d..%d) | Breakpoints: %v | ПКМ / Shift+F10 — контекстное меню",
		"ed.lbl_output":     "OutputPanel (Потоковый лог)",
		"ed.btn_log":        "Добавить 100 строк в OutputPanel",
		"ed.btn_clear":      "Очистить (Clear)",
		"ed.init_log":       "=== Инициализация OutputPanel завершена ===\n",

		// Virtualized Views
		"virt.btn_1k":     "1 000 записей",
		"virt.btn_10k":    "10 000 записей",
		"virt.btn_50k":    "50 000 записей",
		"virt.btn_expand": "Развернуть/Свернуть дерево",

		// Popups, Clipboard & A11y
		"popup.dlg_title":       "Проверка модального диалога (RoleDialog)",
		"popup.dlg_body":        "Модальное окно блокирует клики снаружи и фокусирует вложенные кнопки. Нажмите Escape или кнопку ниже для закрытия.",
		"popup.dlg_confirm":     "Подтвердить",
		"popup.dlg_cancel":      "Отмена",
		"popup.dlg_confirmed":   "Модальный диалог подтверждён",
		"popup.sheet_body":      "Кастомная шторка с ручкой. Свайпните вниз >=64dp или нажмите системную кнопку Назад.",
		"popup.ctx_notify":      "Показать уведомление",
		"popup.ctx_notify_msg":  "Выбрано действие из меню!",
		"popup.ctx_newtab":      "Открыть новую вкладку",
		"popup.ctx_checked":     "Пункт с галочкой (Checked)",
		"popup.ctx_disabled":    "Неактивный пункт (Disabled)",
		"popup.ctx_clear":       "Очистить уведомления",
		"popup.anc_item1":       "Привязанное меню #1",
		"popup.anc_item2":       "Привязанное меню #2",
		"popup.unfocused_body":  "Плавающий попап без перехвата фокуса ввода (OpenUnfocusedPopup)",
		"popup.unfocused_close": "Закрыть попап",
		"popup.tooltip_text":    "Пассивный тултип (пропускает клики сквозь себя)",
		"popup.a11y_hint":       "Нажмите «Снимок AccessibilitySnapshot», чтобы проинспектировать дерево доступности.",
		"popup.a11y_fmt":        "AccessibilityTree: корней=%d, узлов=%d, фокус ID=%d | Button=%d, TextField=%d, Slider=%d, Menu=%d | PerformAction(Slider++): %v",
		"popup.clip_init":       "Текст для проверки буфера обмена UTF-8 (Ctrl+K в этом поле очищает текст)",

		// Profiler
		"prof.title":       "Профилирование CPU и Памяти (FrameObserver, runtime/metrics, pprof, FontContext Cache)",
		"prof.tgl_allocs":  "Отслеживать аллокации на каждый кадр (FrameObserverOptions.TrackAllocations)",
		"prof.tgl_stress":  "Автоматический стресс-генератор нагрузки (Stress Monkey)",
		"prof.btn_gc":      "Принудительный GC + FreeOSMemory",
		"prof.btn_reset":   "Сбросить пиковые метрики кадра",
		"prof.card1_title": "Тайминги кадра и рендерера (FrameSample)",
		"prof.card2_title": "Память и GC (runtime/metrics — 0 STW)",
		"prof.card3_title": "Кэш шрифтов и Стресс-тест (FontContext)",
	})
}
