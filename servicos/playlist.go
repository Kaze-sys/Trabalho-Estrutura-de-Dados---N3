package servicos

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gerenciador-playlist/estruturas"
	"gerenciador-playlist/modelos"
)

const (
	TamanhoMaximoUpload = 15 * 1024 * 1024
	TamanhoMaximoTexto  = 120
)

var (
	ErrIDInvalido           = errors.New("identificador da musica invalido")
	ErrPosicaoInvalida      = errors.New("posicao invalida: utilize inicio ou fim")
	ErrOrdemInvalida        = errors.New("ordem invalida: utilize normal ou inversa")
	ErrFormatoAudioInvalido = errors.New("formato de audio nao suportado: envie arquivos MP3, WAV, OGG ou M4A")
	ErrArquivoMuitoGrande   = errors.New("o arquivo excede o limite maximo de 15 MB")
	ErrArquivoVazio         = errors.New("o arquivo de audio esta vazio")
	ErrCaminhoInvalido      = errors.New("caminho de arquivo invalido")
)

type EstadoPlaylist struct {
	Musicas     []modelos.Musica    `json:"musicas"`
	Nos         []estruturas.InfoNo `json:"nos"`
	Atual       *modelos.Musica     `json:"atual"`
	Tamanho     int                 `json:"tamanho"`
	Repetir     bool                `json:"repetir"`
	Ordem       string              `json:"ordem"`
	PodeVoltar  bool                `json:"podeVoltar"`
	PodeAvancar bool                `json:"podeAvancar"`
}

type ServicoPlaylist struct {
	mu              sync.RWMutex
	lista           *estruturas.Lista
	proximoID       int
	repetir         bool
	dirDemonstracao string
	dirUploads      string
	contadorArquivo atomic.Int64
}

func NovoServicoPlaylist(dirDemonstracao, dirUploads string) (*ServicoPlaylist, error) {
	if err := os.MkdirAll(dirDemonstracao, 0o755); err != nil {
		return nil, fmt.Errorf("erro ao preparar pasta de demonstracao: %w", err)
	}
	if err := os.MkdirAll(dirUploads, 0o755); err != nil {
		return nil, fmt.Errorf("erro ao preparar pasta de uploads: %w", err)
	}

	return &ServicoPlaylist{
		lista:           estruturas.NovaLista(),
		proximoID:       1,
		dirDemonstracao: dirDemonstracao,
		dirUploads:      dirUploads,
	}, nil
}

// CarregarDemonstracao insere as faixas iniciais disponiveis usando a propria lista duplamente encadeada.
func (s *ServicoPlaylist) CarregarDemonstracao(musicas []modelos.Musica) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	carregadas := 0
	for _, musica := range musicas {
		if strings.TrimSpace(musica.Arquivo) == "" {
			continue
		}
		nomeSeguro := filepath.Base(musica.Arquivo)
		if nomeSeguro != musica.Arquivo || strings.HasPrefix(nomeSeguro, ".") {
			continue
		}

		caminho := filepath.Join(s.dirDemonstracao, nomeSeguro)
		info, err := os.Stat(caminho)
		if err != nil || info.IsDir() {
			continue
		}

		musica.ID = s.proximoID
		s.proximoID++
		musica.Arquivo = nomeSeguro
		musica.URLAudio = "/audio/demonstracao/" + nomeSeguro
		musica.Demonstracao = true

		s.lista.InserirFim(musica)
		carregadas++
	}

	return carregadas
}

func (s *ServicoPlaylist) AdicionarMusica(titulo, artista, posicao, nomeOriginal string, conteudo io.Reader) (modelos.Musica, error) {
	titulo = strings.TrimSpace(titulo)
	artista = strings.TrimSpace(artista)
	posicao = strings.ToLower(strings.TrimSpace(posicao))

	if titulo == "" {
		return modelos.Musica{}, errors.New("titulo da musica e obrigatorio")
	}
	if artista == "" {
		return modelos.Musica{}, errors.New("artista da musica e obrigatorio")
	}
	if len(titulo) > TamanhoMaximoTexto || len(artista) > TamanhoMaximoTexto {
		return modelos.Musica{}, errors.New("titulo e artista devem ter no maximo 120 caracteres")
	}
	if posicao != "inicio" && posicao != "fim" {
		return modelos.Musica{}, ErrPosicaoInvalida
	}
	if conteudo == nil {
		return modelos.Musica{}, ErrArquivoVazio
	}

	ext := strings.ToLower(filepath.Ext(nomeOriginal))
	if !extensaoSuportada(ext) {
		return modelos.Musica{}, ErrFormatoAudioInvalido
	}

	dados, err := io.ReadAll(io.LimitReader(conteudo, TamanhoMaximoUpload+1))
	if err != nil {
		return modelos.Musica{}, fmt.Errorf("erro ao ler arquivo de audio: %w", err)
	}
	if len(dados) == 0 {
		return modelos.Musica{}, ErrArquivoVazio
	}
	if len(dados) > TamanhoMaximoUpload {
		return modelos.Musica{}, ErrArquivoMuitoGrande
	}
	if !validarConteudoAudio(ext, dados) {
		return modelos.Musica{}, ErrFormatoAudioInvalido
	}

	nomeSalvo := s.gerarNomeSeguro(nomeOriginal, ext)
	caminhoDestino := filepath.Join(s.dirUploads, nomeSalvo)
	if err := os.WriteFile(caminhoDestino, dados, 0o644); err != nil {
		return modelos.Musica{}, fmt.Errorf("erro ao salvar arquivo de audio: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	musica := modelos.Musica{
		ID:           s.proximoID,
		Titulo:       titulo,
		Artista:      artista,
		Arquivo:      nomeSalvo,
		URLAudio:     "/audio/uploads/" + nomeSalvo,
		Demonstracao: false,
	}

	if err := musica.Validar(); err != nil {
		_ = os.Remove(caminhoDestino)
		return modelos.Musica{}, err
	}

	s.proximoID++
	if posicao == "inicio" {
		s.lista.InserirInicio(musica)
	} else {
		s.lista.InserirFim(musica)
	}

	return musica, nil
}

func (s *ServicoPlaylist) RemoverMusica(id int) (modelos.Musica, error) {
	if id <= 0 {
		return modelos.Musica{}, ErrIDInvalido
	}

	s.mu.Lock()
	musica, err := s.lista.Remover(id)
	if err != nil {
		s.mu.Unlock()
		return modelos.Musica{}, err
	}

	deveRemoverArquivo := !musica.Demonstracao && !s.arquivoEmUso(musica.Arquivo)
	s.mu.Unlock()

	if deveRemoverArquivo {
		caminho := filepath.Join(s.dirUploads, filepath.Base(musica.Arquivo))
		_ = os.Remove(caminho)
	}

	return musica, nil
}

func (s *ServicoPlaylist) SelecionarMusica(id int) (modelos.Musica, error) {
	if id <= 0 {
		return modelos.Musica{}, ErrIDInvalido
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	no, err := s.lista.SelecionarAtual(id)
	if err != nil {
		return modelos.Musica{}, err
	}
	return no.Musica, nil
}

// Avancar move para a proxima musica; com repeticao ativa no ultimo no, retorna ao Inicio sem tornar a lista circular.
func (s *ServicoPlaylist) Avancar() (modelos.Musica, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	no, err := s.lista.Avancar()
	if err == nil {
		return no.Musica, false, nil
	}

	if errors.Is(err, estruturas.ErrFimDaLista) && s.repetir {
		inicio, errInicio := s.lista.IrParaInicio()
		if errInicio != nil {
			return modelos.Musica{}, false, errInicio
		}
		return inicio.Musica, true, nil
	}

	return modelos.Musica{}, false, err
}

func (s *ServicoPlaylist) Retroceder() (modelos.Musica, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	no, err := s.lista.Retroceder()
	if err != nil {
		return modelos.Musica{}, err
	}
	return no.Musica, nil
}

func (s *ServicoPlaylist) Reorganizar(id int, direcao string) error {
	if id <= 0 {
		return ErrIDInvalido
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.lista.Reorganizar(id, strings.ToLower(strings.TrimSpace(direcao)))
}

func (s *ServicoPlaylist) DefinirRepeticao(ativo bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.repetir = ativo
	return s.repetir
}

func (s *ServicoPlaylist) AlternarRepeticao() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.repetir = !s.repetir
	return s.repetir
}

func (s *ServicoPlaylist) ObterEstado(ordem string) (EstadoPlaylist, error) {
	ordem = strings.ToLower(strings.TrimSpace(ordem))
	if ordem == "" {
		ordem = "normal"
	}
	if ordem != "normal" && ordem != "inversa" {
		return EstadoPlaylist{}, ErrOrdemInvalida
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	inverso := ordem == "inversa"
	var musicas []modelos.Musica
	if inverso {
		musicas = s.lista.ListarInverso()
	} else {
		musicas = s.lista.ListarNormal()
	}

	var atual *modelos.Musica
	podeVoltar := false
	podeAvancar := false
	if s.lista.Atual != nil {
		copia := s.lista.Atual.Musica
		atual = &copia
		podeVoltar = s.lista.Atual.Anterior != nil
		podeAvancar = s.lista.Atual.Proximo != nil || s.repetir
	}

	return EstadoPlaylist{
		Musicas:     musicas,
		Nos:         s.lista.ListarNos(inverso),
		Atual:       atual,
		Tamanho:     s.lista.Contar(),
		Repetir:     s.repetir,
		Ordem:       ordem,
		PodeVoltar:  podeVoltar,
		PodeAvancar: podeAvancar,
	}, nil
}

// ResolverCaminhoAudio valida categoria e nome para impedir acesso a diretorios externos.
func (s *ServicoPlaylist) ResolverCaminhoAudio(categoria, nomeArquivo string) (string, error) {
	var dirBase string
	switch categoria {
	case "demonstracao":
		dirBase = s.dirDemonstracao
	case "uploads":
		dirBase = s.dirUploads
	default:
		return "", ErrCaminhoInvalido
	}

	if nomeArquivo == "" || strings.Contains(nomeArquivo, "/") || strings.Contains(nomeArquivo, "\\") || strings.HasPrefix(nomeArquivo, ".") {
		return "", ErrCaminhoInvalido
	}
	if filepath.Base(nomeArquivo) != nomeArquivo {
		return "", ErrCaminhoInvalido
	}

	baseAbs, err := filepath.Abs(dirBase)
	if err != nil {
		return "", ErrCaminhoInvalido
	}
	alvoAbs, err := filepath.Abs(filepath.Join(baseAbs, nomeArquivo))
	if err != nil {
		return "", ErrCaminhoInvalido
	}

	prefixo := baseAbs + string(filepath.Separator)
	if !strings.HasPrefix(alvoAbs, prefixo) {
		return "", ErrCaminhoInvalido
	}

	info, err := os.Stat(alvoAbs)
	if err != nil || info.IsDir() {
		return "", os.ErrNotExist
	}

	return alvoAbs, nil
}

func (s *ServicoPlaylist) arquivoEmUso(nomeArquivo string) bool {
	for no := s.lista.Inicio; no != nil; no = no.Proximo {
		if !no.Musica.Demonstracao && no.Musica.Arquivo == nomeArquivo {
			return true
		}
	}
	return false
}

func (s *ServicoPlaylist) gerarNomeSeguro(nomeOriginal, ext string) string {
	base := strings.TrimSuffix(filepath.Base(nomeOriginal), filepath.Ext(nomeOriginal))
	var limpo strings.Builder
	for _, r := range strings.ToLower(base) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			limpo.WriteRune(r)
		case r == '-' || r == '_' || r == ' ':
			limpo.WriteByte('_')
		}
		if limpo.Len() >= 40 {
			break
		}
	}

	nomeBase := strings.Trim(limpo.String(), "_")
	if nomeBase == "" {
		nomeBase = "musica"
	}

	seq := s.contadorArquivo.Add(1)
	return fmt.Sprintf("%d_%d_%s%s", time.Now().UnixNano(), seq, nomeBase, ext)
}

func extensaoSuportada(ext string) bool {
	switch ext {
	case ".mp3", ".wav", ".ogg", ".m4a":
		return true
	default:
		return false
	}
}

func validarConteudoAudio(ext string, dados []byte) bool {
	amostra := dados
	if len(amostra) > 512 {
		amostra = amostra[:512]
	}
	tipoMIME := http.DetectContentType(amostra)

	switch ext {
	case ".mp3":
		if strings.HasPrefix(tipoMIME, "audio/") {
			return true
		}
		if len(dados) >= 3 && bytes.Equal(dados[:3], []byte("ID3")) {
			return true
		}
		if len(dados) >= 2 && dados[0] == 0xFF && (dados[1]&0xE0) == 0xE0 {
			return true
		}
		return false
	case ".wav":
		if strings.HasPrefix(tipoMIME, "audio/") {
			return true
		}
		return len(dados) >= 12 && bytes.Equal(dados[:4], []byte("RIFF")) && bytes.Equal(dados[8:12], []byte("WAVE"))
	case ".ogg":
		if tipoMIME == "application/ogg" || strings.HasPrefix(tipoMIME, "audio/") {
			return true
		}
		return len(dados) >= 4 && bytes.Equal(dados[:4], []byte("OggS"))
	case ".m4a":
		if strings.HasPrefix(tipoMIME, "audio/") || tipoMIME == "video/mp4" {
			return true
		}
		return len(dados) >= 8 && bytes.Equal(dados[4:8], []byte("ftyp"))
	default:
		return false
	}
}
