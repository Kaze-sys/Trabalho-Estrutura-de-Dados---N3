package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"gerenciador-playlist/controladores"
	"gerenciador-playlist/modelos"
	"gerenciador-playlist/servicos"
)

func main() {
	porta := strings.TrimSpace(os.Getenv("PORT"))
	if porta == "" {
		porta = "8080"
	}

	servico, err := servicos.NovoServicoPlaylist(
		filepath.Join("musicas", "demonstracao"),
		filepath.Join("musicas", "uploads"),
	)
	if err != nil {
		log.Fatalf("erro ao inicializar servico da playlist: %v", err)
	}

	carregadas := servico.CarregarDemonstracao(musicasDemonstracaoIniciais())

	mux := http.NewServeMux()
	controlador := controladores.NovoControladorPlaylist(servico)
	controlador.RegistrarRotas(mux)
	mux.HandleFunc("GET /", servirArquivosWeb("web"))

	servidor := &http.Server{
		Addr:              ":" + porta,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Servidor iniciado em http://localhost:%s (%d musicas de demonstracao carregadas)", porta, carregadas)
	log.Println("Pressione Ctrl+C para encerrar o servidor.")

	if err := servidor.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("erro ao iniciar servidor HTTP: %v", err)
	}
}

func musicasDemonstracaoIniciais() []modelos.Musica {
	return []modelos.Musica{
		{
			Titulo:  "Bossa Antigua",
			Artista: "Kevin MacLeod",
			Arquivo: "bossa_antigua.mp3",
		},
		{
			Titulo:  "Electro Cabello",
			Artista: "Kevin MacLeod",
			Arquivo: "electro_cabello.mp3",
		},
		{
			Titulo:  "Carefree",
			Artista: "Kevin MacLeod",
			Arquivo: "carefree.mp3",
		},
	}
}

// servirArquivosWeb entrega apenas arquivos regulares da pasta web, sem listar diretorios.
func servirArquivosWeb(dirWeb string) http.HandlerFunc {
	baseAbs, err := filepath.Abs(dirWeb)
	if err != nil {
		baseAbs = dirWeb
	}
	if baseReal, err := filepath.EvalSymlinks(baseAbs); err == nil {
		baseAbs = baseReal
	}

	return func(w http.ResponseWriter, r *http.Request) {
		caminhoRelativo := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if caminhoRelativo == "" || caminhoRelativo == "." {
			caminhoRelativo = "index.html"
		}

		alvoAbs, err := filepath.Abs(filepath.Join(baseAbs, filepath.FromSlash(caminhoRelativo)))
		if err != nil {
			http.NotFound(w, r)
			return
		}

		alvoReal, err := filepath.EvalSymlinks(alvoAbs)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		relativo, err := filepath.Rel(baseAbs, alvoReal)
		if err != nil ||
			relativo == ".." ||
			strings.HasPrefix(relativo, ".."+string(filepath.Separator)) ||
			filepath.IsAbs(relativo) {
			http.NotFound(w, r)
			return
		}

		arquivo, err := os.Open(alvoReal)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer arquivo.Close()

		info, err := arquivo.Stat()
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}

		leitor := io.NewSectionReader(arquivo, 0, info.Size())
		http.ServeContent(w, r, info.Name(), info.ModTime(), leitor)
	}
}
