// Команда worker запускает фоновые компоненты включённых модулей.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"mp01/cmd/internal/bootstrap"
)

// main загружает флаги конфигурации и выполняет задачи до сигнала остановки; ошибка даёт ненулевой код выхода.
func main() {
	config := flag.String("config", "configs/development.yaml", "путь конфигурации")
	manifest := flag.String("manifest", "", "путь манифеста вместо значения конфигурации")
	flag.Parse()
	if err := run(*config, *manifest); err != nil {
		log.Fatal(err)
	}
}

// run собирает configPath/manifestPath, готовит каталоги и ожидает задачи или SIGINT/SIGTERM.
func run(configPath, manifestPath string) error {
	runtime, err := bootstrap.Load(configPath, manifestPath)
	if err != nil {
		return err
	}
	if err := runtime.Prepare(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Print("MP01 worker: ожидание задач включённых модулей")
	return runtime.Registry.Run(ctx, runtime.Manifest)
}
