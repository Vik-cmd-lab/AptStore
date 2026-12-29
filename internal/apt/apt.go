// Package apt — обёртка над системными командами dpkg/apt.
package apt

import (
	"os/exec"
	"strconv"
	"strings"
)

// Package — то, что нам нужно знать о пакете.
type Package struct {
	Name      string
	Installed bool
}

// ListInstalled возвращает список установленных пакетов.
func ListInstalled() ([]Package, error) {
	out, err := exec.Command(
		"dpkg-query", "-W", "-f=${Package}\n",
	).Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")

	result := make([]Package, 0, len(lines))
	for _, name := range lines {
		if name == "" {
			continue
		}
		result = append(result, Package{Name: name, Installed: true})
	}
	return result, nil
}

// isInstalled проверяет, установлен ли конкретный пакет.
// dpkg-query возвращает ошибку, если пакета конкретный
func IsInstalled(name string) bool {
	err := exec.Command("dpkg-query", "-W", "-f=${status}", name).Run()
	return err == nil
}

// info возвращает описание пакета (вывод apt-cache show).
// Если show нечего не показал, пробуем policy - для виртуальных пакетов.

func Info(name string) (string, error) {
	out, err := exec.Command("apt-cache", "show", name).Output()
	if err != nil || len(out) == 0 {
		out, err = exec.Command("apt-cache", "policy", name).Output()
	}
	if err != nil {
		return "", err
	}

	// Берём только первый блок (первую версию пакета)
	stanza := strings.Split(string(out), "\n\n")[0]
	fields := parseStanza(stanza)

	var b strings.Builder

	pkgName := fields["Package"]
	if pkgName == "" {
		pkgName = name
	}
	b.WriteString(pkgName + "\n")

	if v := fields["Version"]; v != "" {
		b.WriteString("Version:    " + v + "\n")
	}
	if s := fields["Section"]; s != "" {
		b.WriteString("Section:    " + s + "\n")
	}
	if s := fields["Size"]; s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			b.WriteString("Size:       " + formatBytes(n) + "\n")
		}
	}
	if s := fields["Installed-Size"]; s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			b.WriteString("Installed:  " + formatKB(n) + "\n")
		}
	}
	if h := fields["Homepage"]; h != "" {
		b.WriteString("Homepage:   " + h + "\n")
	}
	if d := fields["Depends"]; d != "" {
		b.WriteString("Depends:    " + d + "\n")
	}
	if r := fields["Recommends"]; r != "" {
		b.WriteString("Recommends: " + r + "\n")
	}

	// Описание: сначала пробуем Description-en, потом Description
	desc := fields["Description-en"]
	if desc == "" {
		desc = fields["Description"]
	}
	if desc != "" {
		b.WriteString("\n" + desc)
	}

	return strings.TrimSpace(b.String()), nil
}

// parseStanza разбирает один блок полей формата apt-cache show.
func parseStanza(stanza string) map[string]string {
	fields := map[string]string{}
	var currentKey string

	for _, line := range strings.Split(stanza, "\n") {
		if line == "" {
			continue
		}
		// Строки-продолжения (описание) начинаются с пробела или таба
		if line[0] == ' ' || line[0] == '\t' {
			if currentKey != "" {
				fields[currentKey] += "\n" + strings.TrimSpace(line)
			}
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			currentKey = strings.TrimSpace(parts[0])
			fields[currentKey] = strings.TrimSpace(parts[1])
		}
	}
	return fields
}

func formatBytes(b int64) string {
	switch {
	case b >= 1024*1024:
		return strconv.FormatFloat(float64(b)/(1024*1024), 'f', 1, 64) + " MB"
	case b >= 1024:
		return strconv.FormatInt(b/1024, 10) + " KB"
	default:
		return strconv.FormatInt(b, 10) + " B"
	}
}

func formatKB(kb int64) string {
	switch {
	case kb >= 1024:
		return strconv.FormatFloat(float64(kb)/1024, 'f', 1, 64) + " MB"
	default:
		return strconv.FormatInt(kb, 10) + " KB"
	}
}

func InstallCmd(name string) *exec.Cmd {
	return exec.Command("sudo", "apt", "install", "-y", name)
}

func RemoveCmd(name string) *exec.Cmd {
	return exec.Command("sudo", "apt", "remove", "-y", name)
}

// InstalledSet возвращает множество имён установленных пакетов.
// Это быстрее, чем вызывать IsInstalled для каждого пакета по отдельности.
func InstalledSet() (map[string]bool, error) {
	out, err := exec.Command(
		"dpkg-query", "-W", "-f=${Package}\n",
	).Output()
	if err != nil {
		return nil, err
	}

	set := make(map[string]bool)
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			set[line] = true
		}
	}
	return set, nil
}

// ListAll возвращает список имён всех пакетов, известных APT (включая неустановленные).
// Использует apt-cache pkgnames, который работает очень быстро.
func ListAll() ([]string, error) {
	out, err := exec.Command("apt-cache", "pkgnames").Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	result := make([]string, 0, len(lines))
	for _, name := range lines {
		if name != "" {
			result = append(result, name)
		}
	}
	return result, nil
}
