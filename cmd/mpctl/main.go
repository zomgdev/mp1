// Команда mpctl проверяет конфигурацию платформы без запуска HTTP и без изменения данных.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"mp01/cmd/internal/bootstrap"
)

// main передаёт аргументы в run и завершает процесс с кодом 1 при ошибке.
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run выполняет validate из args и пишет результат в out; возвращает ошибку команды/валидации.
func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] != "validate" {
		return fmt.Errorf("использование: mpctl validate [-config configs/development.yaml] [-manifest platform.yaml]")
	}
	flags := flag.NewFlagSet("validate", flag.ContinueOnError)
	config := flags.String("config", "configs/development.yaml", "путь конфигурации")
	manifest := flags.String("manifest", "", "путь манифеста вместо значения конфигурации")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("неожиданные аргументы: %v", flags.Args())
	}
	runtime, err := bootstrap.Load(*config, *manifest)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Манифест корректен: %d модулей, включено %d\n", len(runtime.Manifest.Modules), len(runtime.Manifest.Enabled()))
	return err
}
