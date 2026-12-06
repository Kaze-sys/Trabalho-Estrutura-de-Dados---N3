package servicos

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"gerenciador-playlist/estruturas"
	"gerenciador-playlist/modelos"
)

func criarBytesMP3Validos() []byte {
	dados := []byte("ID3\x03\x00\x00\x00\x00\x00\x00")
	return append(dados, bytes.Repeat([]byte{0xFF, 0xFB, 0x90, 0x00}, 16)...)
}

func criarBytesWAVValidos() []byte {
	cabecalho := []byte{
		'R', 'I', 'F', 'F',
		36, 0, 0, 0,
		'W', 'A', 'V', 'E',
		'f', 'm', 't', ' ',
		16, 0, 0, 0,
		1, 0, 1, 0,
		0x44, 0xAC, 0, 0,
		0x88, 0x58, 0x01, 0,
		2, 0, 16, 0,
		'd', 'a', 't', 'a',
		4, 0, 0, 0,
		0, 0, 0, 0,
	}
	return cabecalho
}

func novoServicoTeste(t *testing.T) (*ServicoPlaylist, string, string) {
	t.Helper()
	base := t.TempDir()
	dirDemo := filepath.Join(base, "demonstracao")
	dirUploads := filepath.Join(base, "uploads")

	srv, err := NovoServicoPlaylist(dirDemo, dirUploads)
	if err != nil {
		t.Fatalf("erro ao criar servico: %v", err)
	}
	return srv, dirDemo, dirUploads
}

func TestCarregarDemonstracao(t *testing.T) {
	srv, dirDemo, _ := novoServicoTeste(t)

	if err := os.WriteFile(filepath.Join(dirDemo, "faixa1.mp3"), criarBytesMP3Validos(), 0o644); err != nil {
		t.Fatalf("erro ao criar faixa de demonstracao: %v", err)
	}

	carregadas := srv.CarregarDemonstracao([]modelos.Musica{
		{Titulo: "Demo 1", Artista: "Autor", Arquivo: "faixa1.mp3"},
		{Titulo: "Inexistente", Artista: "Autor", Arquivo: "nao_existe.mp3"},
		{Titulo: "Travessia", Artista: "Autor", Arquivo: "../fora.mp3"},
	})

	if carregadas != 1 {
		t.Fatalf("esperava 1 musica carregada, obteve %d", carregadas)
	}

	estado, err := srv.ObterEstado("normal")
	if err != nil {
		t.Fatalf("erro ao obter estado: %v", err)
	}
	if estado.Tamanho != 1 || estado.Atual == nil || !estado.Atual.Demonstracao {
		t.Fatalf("estado da demonstracao invalido: %+v", estado)
	}
}

func TestAdicionarMusicaInicioEFimEValidacoes(t *testing.T) {
	srv, _, dirUploads := novoServicoTeste(t)

	m1, err := srv.AdicionarMusica("Faixa Final", "Artista 1", "fim", "som.mp3", bytes.NewReader(criarBytesMP3Validos()))
	if err != nil {
		t.Fatalf("erro ao adicionar MP3 no fim: %v", err)
	}

	m2, err := srv.AdicionarMusica("Faixa Inicio", "Artista 2", "inicio", "onda.wav", bytes.NewReader(criarBytesWAVValidos()))
	if err != nil {
		t.Fatalf("erro ao adicionar WAV no inicio: %v", err)
	}

	estado, err := srv.ObterEstado("normal")
	if err != nil {
		t.Fatalf("erro ao obter estado: %v", err)
	}
	if estado.Tamanho != 2 {
		t.Fatalf("esperava 2 musicas, obteve %d", estado.Tamanho)
	}
	if estado.Musicas[0].ID != m2.ID || estado.Musicas[1].ID != m1.ID {
		t.Fatalf("ordem incorreta apos insercoes: %+v", estado.Musicas)
	}

	if _, err := os.Stat(filepath.Join(dirUploads, m1.Arquivo)); err != nil {
		t.Fatalf("esperava arquivo de upload salvo em disco: %v", err)
	}

	// Entradas invalidas
	if _, err := srv.AdicionarMusica("", "Artista", "fim", "a.mp3", bytes.NewReader(criarBytesMP3Validos())); err == nil {
		t.Fatalf("esperava erro para titulo vazio")
	}
	if _, err := srv.AdicionarMusica("Titulo", "   ", "fim", "a.mp3", bytes.NewReader(criarBytesMP3Validos())); err == nil {
		t.Fatalf("esperava erro para artista vazio")
	}
	if _, err := srv.AdicionarMusica(strings.Repeat("a", 121), "Artista", "fim", "a.mp3", bytes.NewReader(criarBytesMP3Validos())); err == nil {
		t.Fatalf("esperava erro para titulo acima de 120 caracteres")
	}
	if _, err := srv.AdicionarMusica("Titulo", "Artista", "meio", "a.mp3", bytes.NewReader(criarBytesMP3Validos())); !errors.Is(err, ErrPosicaoInvalida) {
		t.Fatalf("esperava ErrPosicaoInvalida, obteve %v", err)
	}
	if _, err := srv.ObterEstado("aleatoria"); !errors.Is(err, ErrOrdemInvalida) {
		t.Fatalf("esperava ErrOrdemInvalida, obteve %v", err)
	}
}

func TestValidacaoArquivosUpload(t *testing.T) {
	srv, _, _ := novoServicoTeste(t)

	if _, err := srv.AdicionarMusica("A", "B", "fim", "texto.txt", bytes.NewReader([]byte("ola"))); !errors.Is(err, ErrFormatoAudioInvalido) {
		t.Fatalf("esperava ErrFormatoAudioInvalido para .txt, obteve %v", err)
	}

	if _, err := srv.AdicionarMusica("A", "B", "fim", "vazio.mp3", bytes.NewReader(nil)); !errors.Is(err, ErrArquivoVazio) {
		t.Fatalf("esperava ErrArquivoVazio, obteve %v", err)
	}

	if _, err := srv.AdicionarMusica("A", "B", "fim", "falso.mp3", bytes.NewReader([]byte("<html>nao sou audio</html>"))); !errors.Is(err, ErrFormatoAudioInvalido) {
		t.Fatalf("esperava ErrFormatoAudioInvalido para conteudo falsificado, obteve %v", err)
	}

	grande := append(criarBytesMP3Validos(), make([]byte, TamanhoMaximoUpload+10)...)
	if _, err := srv.AdicionarMusica("A", "B", "fim", "grande.mp3", bytes.NewReader(grande)); !errors.Is(err, ErrArquivoMuitoGrande) {
		t.Fatalf("esperava ErrArquivoMuitoGrande, obteve %v", err)
	}
}

func TestRemoverMusicaTrataArquivos(t *testing.T) {
	srv, dirDemo, dirUploads := novoServicoTeste(t)

	caminhoDemo := filepath.Join(dirDemo, "demo.mp3")
	if err := os.WriteFile(caminhoDemo, criarBytesMP3Validos(), 0o644); err != nil {
		t.Fatalf("erro ao criar demo: %v", err)
	}
	srv.CarregarDemonstracao([]modelos.Musica{{Titulo: "Demo", Artista: "Autor", Arquivo: "demo.mp3"}})

	upload, err := srv.AdicionarMusica("Upload", "Usuario", "fim", "minha.mp3", bytes.NewReader(criarBytesMP3Validos()))
	if err != nil {
		t.Fatalf("erro ao adicionar upload: %v", err)
	}
	caminhoUpload := filepath.Join(dirUploads, upload.Arquivo)

	if _, err := srv.RemoverMusica(0); !errors.Is(err, ErrIDInvalido) {
		t.Fatalf("esperava ErrIDInvalido, obteve %v", err)
	}

	// Remover faixa de demonstracao nao deve apagar arquivo do disco
	if _, err := srv.RemoverMusica(1); err != nil {
		t.Fatalf("erro ao remover demo: %v", err)
	}
	if _, err := os.Stat(caminhoDemo); err != nil {
		t.Fatalf("arquivo de demonstracao nao deveria ter sido apagado: %v", err)
	}

	// Remover upload do usuario deve remover arquivo do disco
	if _, err := srv.RemoverMusica(upload.ID); err != nil {
		t.Fatalf("erro ao remover upload: %v", err)
	}
	if _, err := os.Stat(caminhoUpload); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("arquivo de upload deveria ter sido apagado do disco")
	}
}

func TestRepeticaoENavegacaoPlaylist(t *testing.T) {
	srv, _, _ := novoServicoTeste(t)

	m1, _ := srv.AdicionarMusica("Faixa 1", "A", "fim", "1.mp3", bytes.NewReader(criarBytesMP3Validos()))
	m2, _ := srv.AdicionarMusica("Faixa 2", "B", "fim", "2.mp3", bytes.NewReader(criarBytesMP3Validos()))

	proxima, reiniciada, err := srv.Avancar()
	if err != nil || reiniciada || proxima.ID != m2.ID {
		t.Fatalf("esperava avancar para m2 sem reiniciar, obteve %v / %v / %v", proxima, reiniciada, err)
	}

	// Sem repeticao, deve retornar ErrFimDaLista
	if _, _, err := srv.Avancar(); !errors.Is(err, estruturas.ErrFimDaLista) {
		t.Fatalf("esperava ErrFimDaLista sem repeticao, obteve %v", err)
	}

	// Ativa repeticao e avanca: deve voltar ao inicio mantendo lista nao circular
	if !srv.AlternarRepeticao() {
		t.Fatalf("esperava repeticao ativada")
	}
	proxima, reiniciada, err = srv.Avancar()
	if err != nil || !reiniciada || proxima.ID != m1.ID {
		t.Fatalf("esperava reiniciar em m1, obteve %v / %v / %v", proxima, reiniciada, err)
	}

	estado, _ := srv.ObterEstado("normal")
	if estado.Nos[0].AnteriorID != nil || estado.Nos[len(estado.Nos)-1].ProximoID != nil {
		t.Fatalf("lista nao deve se tornar circular ao ativar repeticao")
	}

	// Selecionar e reorganizar
	if _, err := srv.SelecionarMusica(m2.ID); err != nil {
		t.Fatalf("erro ao selecionar m2: %v", err)
	}
	if err := srv.Reorganizar(m2.ID, "subir"); err != nil {
		t.Fatalf("erro ao subir m2: %v", err)
	}
	if _, err := srv.Retroceder(); !errors.Is(err, estruturas.ErrInicioDaLista) {
		t.Fatalf("esperava ErrInicioDaLista pois m2 agora e o primeiro no, obteve %v", err)
	}
}

func TestResolverCaminhoAudioSeguranca(t *testing.T) {
	srv, dirDemo, _ := novoServicoTeste(t)
	if err := os.WriteFile(filepath.Join(dirDemo, "ok.mp3"), criarBytesMP3Validos(), 0o644); err != nil {
		t.Fatalf("erro ao criar arquivo teste: %v", err)
	}

	if _, err := srv.ResolverCaminhoAudio("demonstracao", "ok.mp3"); err != nil {
		t.Fatalf("esperava resolver caminho valido, obteve %v", err)
	}

	casosInvalidos := [][2]string{
		{"outro", "ok.mp3"},
		{"demonstracao", "../go.mod"},
		{"demonstracao", "sub/ok.mp3"},
		{"uploads", ".gitkeep"},
		{"uploads", "..\\segredo.mp3"},
	}
	for _, caso := range casosInvalidos {
		if _, err := srv.ResolverCaminhoAudio(caso[0], caso[1]); !errors.Is(err, ErrCaminhoInvalido) {
			t.Fatalf("esperava ErrCaminhoInvalido para (%q, %q), obteve %v", caso[0], caso[1], err)
		}
	}

	if _, err := srv.ResolverCaminhoAudio("demonstracao", "nao_existe.mp3"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("esperava os.ErrNotExist para arquivo ausente, obteve %v", err)
	}
}

func TestConcorrenciaServico(t *testing.T) {
	srv, _, _ := novoServicoTeste(t)
	_, _ = srv.AdicionarMusica("Base", "Autor", "fim", "base.mp3", bytes.NewReader(criarBytesMP3Validos()))

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = srv.AdicionarMusica("Concorrente", "Autor", "fim", "c.mp3", bytes.NewReader(criarBytesMP3Validos()))
			_, _ = srv.ObterEstado("normal")
			_, _ = srv.ObterEstado("inversa")
			srv.AlternarRepeticao()
			_, _, _ = srv.Avancar()
		}()
	}
	wg.Wait()

	estado, err := srv.ObterEstado("normal")
	if err != nil || estado.Tamanho != 9 {
		t.Fatalf("esperava 9 musicas apos operacoes concorrentes, obteve %d (err=%v)", estado.Tamanho, err)
	}
}
