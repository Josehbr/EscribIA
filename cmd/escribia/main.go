package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/Josehbr/EscribIA/internal/app"
	"github.com/Josehbr/EscribIA/internal/provider"
)

var version = "dev"

func main() {
	// Carrega variáveis de ambiente do .env antes de qualquer coisa.
	// Ordem de busca: .env no diretório atual → ~/.config/escribia/.env
	if err := provider.LoadDotEnv(provider.DefaultDotEnvPaths()...); err != nil {
		fmt.Fprintf(os.Stderr, "Aviso: falha ao carregar .env: %v\n", err)
	}

	// Contexto raiz com cancelamento via Ctrl+C — propaga para requests HTTP em curso.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Printf("EscribIA %s - CLI com Times e Tools\n\n", version)

	scanner := bufio.NewScanner(os.Stdin)
	sess, err := app.Setup(scanner)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if sess == nil {
		fmt.Println("Saindo...")
		return
	}

	app.ChatLoop(ctx, sess, scanner)
	fmt.Println("\nTchau!")
}
