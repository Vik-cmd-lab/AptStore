package ui

import (
	"fmt"
	"strings"

	"github.com/Vik-cmd-lab/AptStore/internal/apt"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// 1. элемент списка (пакет)

type item struct {
	name      string
	installed bool
}

// Title - то что видно в списке слева. Здесь рисуем иконку статуса.
func (i item) Title() string {
	icon := "○" // не установлен
	if i.installed {
		icon = "✓"
	}
	return fmt.Sprintf("%s  %s", icon, i.name)
}

// Description не используем, но интерфейс требует
func (i item) Description() string { return "" }

func (i item) FilterValue() string { return i.name }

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
	list      list.Model
	vp        viewport.Model
	width     int
	height    int
	lastPkg   string
	focusList bool // true - фокус на списке, false - на viewport
	err       error

	// Подтверждение (модалка):
	confirmAction string //"" (нет), "install" или "remove"
	confirmPkg    string // имя пакета
	confirmInst   bool   // установлен ли?
}

func NewModel() Model {
	d := list.NewDefaultDelegate()
	d.ShowDescription = false

	accent := lipgloss.AdaptiveColor{Light: "205", Dark: "212"}
	d.Styles.SelectedTitle = lipgloss.NewStyle().
		Foreground(accent).
		Bold(true)

	l := list.New(nil, d, 0, 0)
	l.Title = "Пакеты"
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)

	// Красивая рамка вокруг списка
	l.Styles.Title = lipgloss.NewStyle().
		Foreground(accent).
		Bold(true)

	vp := viewport.New(0, 0)
	vp.SetContent("Выберите пакет слева…")

	return Model{
		list:      l,
		vp:        vp,
		focusList: true,
	}
}

// init - вызывается один раз при старте. Грузим установленные пакеты.
func (m Model) Init() tea.Cmd {
	return loadInstalledCmd()
}

// 4. Команды (Cmd) - фоновые операции

func loadInstalledCmd() tea.Cmd {
	return func() tea.Msg {
		pkgs, err := apt.ListInstalled()
		if err != nil {
			return errMsg{err}
		}
		items := make([]list.Item, len(pkgs))
		for i, p := range pkgs {
			items[i] = item{name: p.Name, installed: p.Installed}
		}
		return installedMsg(items)
	}
}

func loadInfoCmd(name string) tea.Cmd {
	return func() tea.Msg {
		text, err := apt.Info(name)
		if err != nil {
			return infoMsg{name: name, text: "Не удалось получить информацию" + err.Error()}
		}
		return infoMsg{name: name, text: text}
	}
}

// 5. Update - реакция на события

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		leftW := m.width/2 - 1
		rightW := m.width - leftW - 1
		m.list.SetSize(leftW-2, m.height-4)
		m.vp.Width = rightW - 2
		m.vp.Height = m.height - 4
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

	case infoMsg:
		// Показываем только если это всё ещё выбранный пакет.
		if msg.name == m.lastPkg {
			m.vp.SetContent(msg.text)
			m.vp.GotoTop()
		}

	case actionDoneMsg:
		if msg.err != nil {
			m.err = msg.err
		}
		// После установки/удаления перечитываем список установленных.
		cmds = append(cmds, loadInstalledCmd())

	case errMsg:
		m.err = msg.err

	case tea.KeyMsg:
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

func (m Model) View() string {
	if m.confirmAction != "" {
		return m.viewConfirm()
	}

	leftW := m.width/2 - 1
	rightW := m.width - leftW - 1

	leftPanel := renderPanel("Пакеты", m.list.View(), leftW, m.height-2, m.focusList)
	rightPanel := renderPanel("Информация", m.vp.View(), rightW, m.height-2, !m.focusList)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
}

func (m Model) viewConfirm() string {
	var verb, warning string

	if m.confirmAction == "install" {
		verb = "Установить пакет"
		if m.confirmInst {
			warning = "\n(Пакет уже установлен — всё равно запустить apt install?)"
		}
	} else {
		verb = "Удалить пакет"
		if !m.confirmInst {
			warning = "\n(Пакет сейчас не установлен)"
		}
	}

	content := fmt.Sprintf(
		"%s «%s»?%s\n\n  [y / Enter] Да      [n / Esc] Отмена",
		verb, m.confirmPkg, warning,
	)

	dialog := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("212")).
		Padding(1, 2).
		Render(content)

	if m.width == 0 || m.height == 0 {
		return dialog
	}

	return lipgloss.Place(
		m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		dialog,
	)
}

// renderPanel рисует рамку с заголовком.
func renderPanel(title, content string, width, height int, focused bool) string {
	borderColor := lipgloss.AdaptiveColor{Light: "240", Dark: "240"}
	titleColor := lipgloss.AdaptiveColor{Light: "244", Dark: "244"}
	if focused {
		borderColor = lipgloss.AdaptiveColor{Light: "205", Dark: "212"}
		titleColor = borderColor
	}

	bc := lipgloss.NewStyle().Foreground(borderColor)
	tc := lipgloss.NewStyle().Foreground(titleColor).Bold(true)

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
		Height(height - 2)

	inner := contentStyle.Render(content)

	lines := []string{top}
	for _, line := range strings.Split(inner, "\n") {
		pad := innerW - lipgloss.Width(line)
		if pad < 0 {
			pad = 0
		}
		lines = append(lines, bc.Render("│")+line+strings.Repeat(" ", pad)+bc.Render("│"))
	}
	lines = append(lines, bc.Render("╰"+strings.Repeat("─", innerW)+"╯"))

	return strings.Join(lines, "\n")
}
