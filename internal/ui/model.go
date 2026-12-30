// Package ui - реализует TUI интерфейс
package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
	"github.com/Vik-cmd-lab/AptStore/internal/apt"
)

var (
	colBg     = compat.AdaptiveColor{Light: lipgloss.Color("#e6e7ed"), Dark: lipgloss.Color("#1a1b26")}
	colAccent = compat.AdaptiveColor{Light: lipgloss.Color("#2e7de9"), Dark: lipgloss.Color("#7aa2f7")}
	colMuted  = compat.AdaptiveColor{Light: lipgloss.Color("#8990a8"), Dark: lipgloss.Color("#565f89")}
	colText   = compat.AdaptiveColor{Light: lipgloss.Color("#343b58"), Dark: lipgloss.Color("#c0caf5")}
	colGreen  = compat.AdaptiveColor{Light: lipgloss.Color("#587539"), Dark: lipgloss.Color("#9ece6a")}
	colRed    = compat.AdaptiveColor{Light: lipgloss.Color("#8c4351"), Dark: lipgloss.Color("#f7768e")}
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

type spinnerTickMsg struct{}

func spinnerTick() tea.Cmd {
	return tea.Tick(90*time.Millisecond, func(time.Time) tea.Msg {
		return spinnerTickMsg{}
	})
}

func (m Model) renderFooter() string {
	keyStyle := lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(colMuted)
	errStyle := lipgloss.NewStyle().Foreground(colRed).Bold(true)

	key := func(k, d string) string {
		return keyStyle.Render(k) + " " + descStyle.Render(d)
	}

	hints := strings.Join([]string{
		key("i", "install"),
		key("r", "remove"),
		key("/", "filter"),
		key("tab", "focus"),
		key("q", "quit"),
		key("a", "all/installed"),
	}, descStyle.Render("  •  "))

	if m.err != nil {
		hints = errStyle.Render("✗ "+m.err.Error()) + descStyle.Render("  •  ") + hints
	}

	return lipgloss.NewStyle().Padding(0, 1).Render(hints)
}

// 1. элемент списка (пакет)

type item struct {
	name      string
	lower     string
	installed bool
}

// Title - то что видно в списке слева. Здесь рисуем иконку статуса.
func (i item) Title() string {
	icon := "\uf4aa" // not installed
	if i.installed {
		icon = "\uf111"
	}
	return fmt.Sprintf("%s  %s", icon, i.name)
}

// Description не используем, но интерфейс требует
func (i item) Description() string { return "" }

func (i item) FilterValue() string { return i.lower }

// 2. Сообщения (Msg) - то, что происходит в Update

type (
	installedMsg []list.Item
	infoMsg      struct {
		name string
		text string
	}
)

type actionDoneMsg struct {
	name   string
	action string
	err    error
}

type errMsg struct{ err error }

// 3. Модель - всё состояние приложения

type Model struct {
	list        list.Model
	vp          viewport.Model
	width       int
	height      int
	lastPkg     string
	focusList   bool // true - focus on list, false - on viewport
	err         error
	showAll     bool
	loading     bool
	spinFrame   int
	loadingText string

	// Подтверждение (модалка):
	confirmAction string // install" or "remove"
	confirmPkg    string // package name
	confirmInst   bool   // installed?
}

func NewModel() Model {
	isDark := lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
	d := list.NewDefaultDelegate()
	d.ShowDescription = false
	d.Styles = list.NewDefaultItemStyles(isDark)
	accent := compat.AdaptiveColor{Light: lipgloss.Color("205"), Dark: lipgloss.Color("212")}
	d.Styles.SelectedTitle = lipgloss.NewStyle().Foreground(colAccent).Background(colBg).Bold(true)
	d.Styles.NormalTitle = d.Styles.NormalTitle.Background(colBg)
	l := list.New(nil, d, 0, 0)
	l.Filter = fastFilter
	l.Title = "Пакеты"
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)

	// Красивая рамка вокруг списка
	l.Styles.Title = lipgloss.NewStyle().
		Foreground(accent).
		Bold(true)

	vp := viewport.New()
	vp.SetContent("Select a package…")

	return Model{
		list:        l,
		vp:          vp,
		focusList:   true,
		loading:     true,
		loadingText: "Loading package index…",
	}
}

// Init вызывается один раз при старте.
func (m Model) Init() tea.Cmd {
	return tea.Batch(loadPackagesCmd(m.showAll), spinnerTick())
}

// 4. Commands (Cmd)

func loadPackagesCmd(showAll bool) tea.Cmd {
	return func() tea.Msg {
		// 1. В любом случае получаем множество установленных пакетов.
		installedSet, err := apt.InstalledSet()
		if err != nil {
			return errMsg{err}
		}

		// 2. Если нужны только установленные — берём ключи из map.
		if !showAll {
			items := make([]list.Item, 0, len(installedSet))
			for name := range installedSet {
				items = append(items, item{name: name, lower: strings.ToLower(name), installed: true})
			}
			return installedMsg(items)
		}

		// 3. Если нужны все — берём полный список и размечаем статусы.
		allNames, err := apt.ListAll()
		if err != nil {
			return errMsg{err}
		}

		items := make([]list.Item, 0, len(allNames))
		for _, name := range allNames {
			items = append(items, item{
				name:      name,
				lower:     strings.ToLower(name),
				installed: installedSet[name],
			})
		}
		return installedMsg(items)
	}
}

func loadInfoCmd(name string) tea.Cmd {
	return func() tea.Msg {
		text, err := apt.Info(name)
		if err != nil {
			return infoMsg{name: name, text: "Failed to obtain information" + err.Error()}
		}
		return infoMsg{name: name, text: text}
	}
}

// 5. Update - реакция на события

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case spinnerTickMsg:
		if !m.loading {
			return m, nil
		}
		m.spinFrame++
		return m, spinnerTick()

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		leftW := m.width/2 - 1
		rightW := m.width - leftW - 1
		m.list.SetSize(leftW-2, m.height-4)
		m.vp.SetWidth(rightW - 2)
		m.vp.SetHeight(m.height - 4)
		return m, nil

	case installedMsg:
		m.list.SetItems(msg)
		// пересчитываем размер после установки элементов
		if m.width > 0 {
			m.list.SetSize(m.width/2-3, m.height-4)
		}
		if len(msg) > 0 {
			m.list.Select(0)
			if it, ok := m.list.SelectedItem().(item); ok {
				m.lastPkg = it.name
				cmds = append(cmds, loadInfoCmd(it.name))
			}
		}
		m.loading = false

	case infoMsg:
		if msg.name == m.lastPkg {
			w := m.vp.Width()
			if w <= 0 {
				w = 60
			}
			m.vp.SetContent(formatInfo(msg.text, w))
			m.vp.GotoTop()
		}

	case actionDoneMsg:
		if msg.err != nil {
			m.err = msg.err
		}
		// После установки/удаления перечитываем список установленных.
		m.loading = true
		m.loadingText = "Refreshing package list…"
		cmds = append(cmds, loadPackagesCmd(m.showAll), spinnerTick())

	case errMsg:
		m.err = msg.err
		m.loading = false

	case tea.KeyPressMsg:

		if m.loading {
			if msg.String() == "ctrl+c" || msg.String() == "q" {
				return m, tea.Quit
			}
			return m, nil
		}

		// Если открыта модалка подтверждения — перехватываем все клавиши
		if m.confirmAction != "" {
			switch msg.String() {
			case "y", "Y", "enter":
				action := m.confirmAction
				pkgName := m.confirmPkg
				m.confirmAction = ""
				m.confirmPkg = ""

				if action == "install" {
					return m, tea.ExecProcess(apt.InstallCmd(pkgName), func(err error) tea.Msg {
						return actionDoneMsg{name: pkgName, action: action, err: err}
					})
				}
				return m, tea.ExecProcess(apt.RemoveCmd(pkgName), func(err error) tea.Msg {
					return actionDoneMsg{name: pkgName, action: action, err: err}
				})

			case "n", "N", "esc":
				m.confirmAction = ""
				m.confirmPkg = ""
				return m, nil

			case "ctrl+c":
				return m, tea.Quit
			}
			// Остальные клавиши в модалке игнорируем
			return m, nil
		}

		// Глобальные клавиши, которые работают всегда (кроме режима фильтра).
		if m.list.FilterState() != list.Filtering {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "tab":
				m.focusList = !m.focusList
				return m, nil

			case "i":
				if it, ok := m.list.SelectedItem().(item); ok {
					m.confirmAction = "install"
					m.confirmPkg = it.name
					m.confirmInst = it.installed
				}
				return m, nil

			case "r":
				if it, ok := m.list.SelectedItem().(item); ok {
					m.confirmAction = "remove"
					m.confirmPkg = it.name
					m.confirmInst = it.installed
				}

				return m, nil

			case "a":
				m.showAll = !m.showAll
				m.loading = true
				if m.showAll {
					m.loadingText = "Loading all packages…"
				} else {
					m.loadingText = "Loading installed packages…"
				}
				m.list.ResetFilter()
				m.list.SetItems(nil)
				return m, tea.Batch(loadPackagesCmd(m.showAll), spinnerTick())
			}
		}
	}

	// Обновляем list и viewport в зависимости от фокуса.
	if m.focusList {
		m.list, cmd = m.list.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		m.vp, cmd = m.vp.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Если выделение в списке изменилось — подгружаем новую инфу.
	if m.focusList && m.list.FilterState() != list.Filtering {
		if it, ok := m.list.SelectedItem().(item); ok && it.name != m.lastPkg {
			m.lastPkg = it.name
			cmds = append(cmds, loadInfoCmd(it.name))
		}
	}

	return m, tea.Batch(cmds...)
}

// 6. View - отрисовка

func (m Model) View() tea.View {
	var content string
	if m.loading {
		content = m.loadingView()
	} else if m.confirmAction != "" {
		content = m.viewConfirm()
	} else {
		leftW := m.width/2 - 1
		rightW := m.width - leftW - 1
		title := "Packages (installed)"
		if m.showAll {
			title = "Packages (all)"
		}
		leftPanel := renderPanel(title, m.list.View(), leftW, m.height-3, m.focusList)
		rightPanel := renderPanel("Info", m.vp.View(), rightW, m.height-3, !m.focusList)
		main := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
		content = lipgloss.JoinVertical(lipgloss.Left, main, m.renderFooter())
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (m Model) viewConfirm() string {
	var verb, warning, icon string
	border := colGreen

	if m.confirmAction == "install" {
		verb = "Install package"
		icon = "\uf019" // download / install
		if m.confirmInst {
			warning = "\n" + lipgloss.NewStyle().Foreground(colMuted).
				Render("The package is already installed — should I still run apt install?")
		}
	} else {
		verb = "Delete package"
		icon = "\uf1f8" // trash
		border = colRed
		if !m.confirmInst {
			warning = "\n" + lipgloss.NewStyle().Foreground(colMuted).
				Render("Package not currently installed")
		}
	}

	accent := lipgloss.NewStyle().Foreground(border).Bold(true)
	muted := lipgloss.NewStyle().Foreground(colMuted)
	pkgStyle := lipgloss.NewStyle().Foreground(colText).Bold(true)

	content := fmt.Sprintf(
		"%s %s «%s»?%s\n\n%s   %s",
		accent.Render(icon),
		accent.Render(verb),
		pkgStyle.Render(m.confirmPkg),
		warning,
		accent.Render("[y / Enter]"),
		muted.Render("Да"),
	) + "      " + accent.Render("[n / Esc]") + " " + muted.Render("Cancel")

	dialog := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(1, 3).
		Render(content)

	if m.width == 0 || m.height == 0 {
		return dialog
	}

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		dialog,
	)
}

// renderPanel рисует рамку с заголовком.
func renderPanel(title, content string, width, height int, focused bool) string {
	borderColor := colMuted
	titleColor := colMuted
	if focused {
		borderColor = colAccent
		titleColor = colAccent
	}

	bgStyle := lipgloss.NewStyle().Background(colBg)
	bgSample := bgStyle.Render(" ")
	bgSeq := ""
	if idx := strings.Index(bgSample, " "); idx > 0 {
		bgSeq = bgSample[:idx]
	}

	bc := lipgloss.NewStyle().Foreground(borderColor).Background(colBg)
	tc := lipgloss.NewStyle().Foreground(titleColor).Background(colBg).Bold(true)

	innerW := width - 2
	if innerW < 10 {
		innerW = 10
	}

	titleRendered := tc.Render(" " + title + " ")
	titleLen := len([]rune(title)) + 2
	fillLen := innerW - titleLen - 1
	if fillLen < 0 {
		fillLen = 0
	}

	top := bc.Render("╭─") + titleRendered + bc.Render(strings.Repeat("─", fillLen)+"╮")

	contentStyle := lipgloss.NewStyle().
		Width(innerW).
		MaxWidth(innerW).
		Height(height - 2).
		Background(colBg).
		Foreground(colText)

	inner := contentStyle.Render(content)

	lines := []string{top}
	for _, line := range strings.Split(inner, "\n") {
		pad := innerW - lipgloss.Width(line)
		if pad < 0 {
			pad = 0
		}

		fixed := line
		if bgSeq != "" {
			fixed = strings.ReplaceAll(fixed, "\x1b[0m", "\x1b[0m"+bgSeq)
			fixed = strings.ReplaceAll(fixed, "\x1b[m", "\x1b[m"+bgSeq)
			fixed = strings.ReplaceAll(fixed, "\x1b[49m", "\x1b[49m"+bgSeq)
		}

		row := bgStyle.Render(fixed + strings.Repeat(" ", pad))
		lines = append(lines, bc.Render("│")+row+bc.Render("│"))
	}
	lines = append(lines, bc.Render("╰"+strings.Repeat("─", innerW)+"╯"))

	return strings.Join(lines, "\n")
}

// wrapLine переносит длинную строку по словам под заданную ширину.
func wrapLine(s string, width int) string {
	if width < 10 || lipgloss.Width(s) <= width {
		return s
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return s
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		if lipgloss.Width(cur)+1+lipgloss.Width(w) > width {
			lines = append(lines, cur)
			cur = w
		} else {
			cur += " " + w
		}
	}
	lines = append(lines, cur)
	return strings.Join(lines, "\n")
}

// formatInfo оформляет текст правой панели: иконки, жирный заголовок,
// приглушённые ключи и перенос длинных строк по ширине viewport.
func formatInfo(text string, width int) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(compat.AdaptiveColor{
			Light: lipgloss.Color("205"),
			Dark:  lipgloss.Color("212"),
		}).
		Bold(true)

	iconStyle := lipgloss.NewStyle().
		Foreground(compat.AdaptiveColor{
			Light: lipgloss.Color("205"),
			Dark:  lipgloss.Color("212"),
		})

	keyStyle := lipgloss.NewStyle().
		Foreground(compat.AdaptiveColor{
			Light: lipgloss.Color("244"),
			Dark:  lipgloss.Color("244"),
		})

	// Иконки для полей (Nerd Font v3)
	icons := map[string]string{
		"Version:":    "\uf02b", // тег
		"Section:":    "\uf07b", // папка
		"Size:":       "\uf0a0", // диск / размер
		"Installed:":  "\uf187", // коробка / установлено
		"Homepage:":   "\uf0ac", // глобус
		"Depends:":    "\uf0c1", // цепочка / зависимости
		"Recommends:": "\uf164", // палец вверх
	}

	var out []string
	lines := strings.Split(text, "\n")
	descStarted := false

	for i, line := range lines {
		// Первая строка — имя пакета
		if i == 0 {
			out = append(out, iconStyle.Render("\uf487")+" "+titleStyle.Render(line), "")
			continue
		}

		// Пустая строка — разделитель
		if strings.TrimSpace(line) == "" {
			out = append(out, "")
			continue
		}

		// Поле вида "Key: value"
		if idx := strings.Index(line, ":"); idx > 0 && idx < 15 {
			key := line[:idx+1]
			val := line[idx+1:]

			icon, ok := icons[key]
			if !ok {
				icon = "\uf111" // дефолтный кружок, если поле новое
			}

			styled := iconStyle.Render(icon) + " " + keyStyle.Render(key) + val
			out = append(out, wrapLine(styled, width))
			continue
		}

		// Описание: первая строка получает иконку info, остальные — отступ
		if !descStarted {
			descStarted = true
			styled := iconStyle.Render("\uf05a") + " " + line
			out = append(out, wrapLine(styled, width))
		} else {
			out = append(out, wrapLine("  "+line, width))
		}
	}

	return strings.Join(out, "\n")
}

func (m Model) loadingView() string {
	frame := spinnerFrames[m.spinFrame%len(spinnerFrames)]

	spin := lipgloss.NewStyle().Foreground(colAccent).Bold(true).Render(frame)
	text := lipgloss.NewStyle().Foreground(colText).Bold(true).Render(" " + m.loadingText)
	hint := lipgloss.NewStyle().Foreground(colMuted).Render("This may take a moment…")

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colAccent).
		Padding(1, 3).
		Render(spin + text + "\n\n" + hint)

	if m.width == 0 || m.height == 0 {
		return box
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// fastFilter — быстрый фильтр без fuzzy: простая подстрока (case-insensitive).
// Fuzzy на 80k пакетов фризит UI на каждое нажатие клавиши.
func fastFilter(term string, targets []string) []list.Rank {
	term = strings.ToLower(term)
	if term == "" {
		ranks := make([]list.Rank, len(targets))
		for i := range targets {
			ranks[i] = list.Rank{Index: i}
		}
		return ranks
	}

	var ranks []list.Rank
	for i, t := range targets {
		if idx := strings.Index(t, term); idx >= 0 {
			matched := make([]int, len(term))
			for j := 0; j < len(term); j++ {
				matched[j] = idx + j
			}
			ranks = append(ranks, list.Rank{Index: i, MatchedIndexes: matched})
		}
	}
	return ranks
}
