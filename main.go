package main

import (
	"fmt"

	"github.com/Vik-cmd-lab/AptStore/internal/apt"
)

func main() {
	pkgs, err := apt.ListInstalled()
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Printf("Установлено пакетов: %d\n", len(pkgs))
	for i, p := range pkgs {
		if i >= 5 {
			fmt.Printf("... и ещё %d\n", len(pkgs)-5)
			break
		}
		fmt.Println(" -", p.Name)
	}
}
