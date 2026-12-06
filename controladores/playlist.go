package controladores

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"gerenciador-playlist/estruturas"
	"gerenciador-playlist/modelos"
	"gerenciador-playlist/servicos"
)

type ControladorPlaylist struct {
	servico *servicos.ServicoPlaylist
}

type RespostaAPI struct {
	Mensagem      string                   `json:"mensagem,omitempty"`
	Erro          string                   `json:"erro,omitempty"`
	Reiniciada    bool                     `json:"reiniciada,omitempty"`
	FimDaPlaylist bool                     `json:"fimDaPlaylist,omitempty"`
	Musica        *modelos.Musica          `json:"musica,omitempty"`
	Playlist      *servicos.EstadoPlaylist `json:"playlist,omitempty"`
}

type requisicaoReorganizar struct {
	Direcao string `json:"direcao"`
}

type requisicaoRepeticao struct {
	Repetir *bool `json:"repetir"`
}

func NovoControladorPlaylist(servico *servicos.ServicoPlaylist) *ControladorPlaylist {
	return &ControladorPlaylist{servico: servico}
}

func (c *ControladorPlaylist) RegistrarRotas(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/playlist", c.obterPlaylist)
	mux.HandleFunc("POST /api/musicas", c.adicionarMusica)
	mux.HandleFunc("DELETE /api/musicas/{id}", c.removerMusica)
	mux.HandleFunc("POST /api/musicas/{id}/selecionar", c.selecionarMusica)
	mux.HandleFunc("POST /api/musicas/{id}/reorganizar", c.reorganizarMusica)
	mux.HandleFunc("POST /api/playlist/avancar", c.avancar)
	mux.HandleFunc("POST /api/playlist/retroceder", c.retroceder)
	mux.HandleFunc("POST /api/playlist/repeticao", c.atualizarRepeticao)
	mux.HandleFunc("GET /audio/{categoria}/{arquivo}", c.servirAudio)
}

func (c *ControladorPlaylist) obterPlaylist(w http.ResponseWriter, r *http.Request) {
	ordem := r.URL.Query().Get("ordem")
	estado, err := c.servico.ObterEstado(ordem)
	if err != nil {
		responderErro(w, http.StatusBadRequest, err.Error())
		return
	}

	responderJSON(w, http.StatusOK, RespostaAPI{Playlist: &estado})
}

func (c *ControladorPlaylist) adicionarMusica(w http.ResponseWriter, r *http.Request) {
	limiteCorpo := int64(servicos.TamanhoMaximoUpload + (1 << 20))
	r.Body = http.MaxBytesReader(w, r.Body, limiteCorpo)

	if err := r.ParseMultipartForm(4 << 20); err != nil {
		var erroLimite *http.MaxBytesError
		if errors.As(err, &erroLimite) {
			responderErro(w, http.StatusRequestEntityTooLarge, servicos.ErrArquivoMuitoGrande.Error())
			return
		}
		responderErro(w, http.StatusBadRequest, "erro ao processar os dados enviados")
		return
	}

	titulo := r.FormValue("titulo")
	artista := r.FormValue("artista")
	posicao := r.FormValue("posicao")
	if strings.TrimSpace(posicao) == "" {
		posicao = "fim"
	}

	arquivo, cabecalho, err := r.FormFile("arquivo")
	if err != nil {
		responderErro(w, http.StatusBadRequest, "selecione um arquivo de audio valido")
		return
	}
	defer arquivo.Close()

	musica, err := c.servico.AdicionarMusica(titulo, artista, posicao, cabecalho.Filename, arquivo)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, servicos.ErrArquivoMuitoGrande) {
			status = http.StatusRequestEntityTooLarge
		}
		responderErro(w, status, err.Error())
		return
	}

	estado, _ := c.servico.ObterEstado(ordemSegura(r))
	mensagem := "Música adicionada ao final da playlist."
	if strings.EqualFold(strings.TrimSpace(posicao), "inicio") {
		mensagem = "Música adicionada no início da playlist."
	}

	responderJSON(w, http.StatusCreated, RespostaAPI{
		Mensagem: mensagem,
		Musica:   &musica,
		Playlist: &estado,
	})
}

func (c *ControladorPlaylist) removerMusica(w http.ResponseWriter, r *http.Request) {
	id, err := lerID(r)
	if err != nil {
		responderErro(w, http.StatusBadRequest, servicos.ErrIDInvalido.Error())
		return
	}

	musica, err := c.servico.RemoverMusica(id)
	if err != nil {
		responderErro(w, mapearStatusErro(err), err.Error())
		return
	}

	estado, _ := c.servico.ObterEstado(ordemSegura(r))
	responderJSON(w, http.StatusOK, RespostaAPI{
		Mensagem: "Música removida da playlist.",
		Musica:   &musica,
		Playlist: &estado,
	})
}

func (c *ControladorPlaylist) selecionarMusica(w http.ResponseWriter, r *http.Request) {
	id, err := lerID(r)
	if err != nil {
		responderErro(w, http.StatusBadRequest, servicos.ErrIDInvalido.Error())
		return
	}

	musica, err := c.servico.SelecionarMusica(id)
	if err != nil {
		responderErro(w, mapearStatusErro(err), err.Error())
		return
	}

	estado, _ := c.servico.ObterEstado(ordemSegura(r))
	responderJSON(w, http.StatusOK, RespostaAPI{
		Mensagem: "Música atual atualizada.",
		Musica:   &musica,
		Playlist: &estado,
	})
}

func (c *ControladorPlaylist) reorganizarMusica(w http.ResponseWriter, r *http.Request) {
	id, err := lerID(r)
	if err != nil {
		responderErro(w, http.StatusBadRequest, servicos.ErrIDInvalido.Error())
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	var req requisicaoReorganizar
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responderErro(w, http.StatusBadRequest, "corpo da requisicao invalido")
		return
	}

	if err := c.servico.Reorganizar(id, req.Direcao); err != nil {
		responderErro(w, mapearStatusErro(err), err.Error())
		return
	}

	estado, _ := c.servico.ObterEstado(ordemSegura(r))
	responderJSON(w, http.StatusOK, RespostaAPI{
		Mensagem: "Ordem da playlist atualizada.",
		Playlist: &estado,
	})
}

func (c *ControladorPlaylist) avancar(w http.ResponseWriter, r *http.Request) {
	musica, reiniciada, err := c.servico.Avancar()
	if err != nil {
		estado, _ := c.servico.ObterEstado(ordemSegura(r))
		if errors.Is(err, estruturas.ErrFimDaLista) {
			responderJSON(w, http.StatusConflict, RespostaAPI{
				Erro:          err.Error(),
				FimDaPlaylist: true,
				Playlist:      &estado,
			})
			return
		}
		responderErro(w, mapearStatusErro(err), err.Error())
		return
	}

	estado, _ := c.servico.ObterEstado(ordemSegura(r))
	mensagem := "Avançou para a próxima música."
	if reiniciada {
		mensagem = "Playlist reiniciada a partir da primeira música."
	}

	responderJSON(w, http.StatusOK, RespostaAPI{
		Mensagem:   mensagem,
		Reiniciada: reiniciada,
		Musica:     &musica,
		Playlist:   &estado,
	})
}

func (c *ControladorPlaylist) retroceder(w http.ResponseWriter, r *http.Request) {
	musica, err := c.servico.Retroceder()
	if err != nil {
		responderErro(w, mapearStatusErro(err), err.Error())
		return
	}

	estado, _ := c.servico.ObterEstado(ordemSegura(r))
	responderJSON(w, http.StatusOK, RespostaAPI{
		Mensagem: "Retornou para a música anterior.",
		Musica:   &musica,
		Playlist: &estado,
	})
}

func (c *ControladorPlaylist) atualizarRepeticao(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)

	var req requisicaoRepeticao
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		responderErro(w, http.StatusBadRequest, "corpo da requisicao invalido")
		return
	}

	var ativo bool
	if req.Repetir != nil {
		ativo = c.servico.DefinirRepeticao(*req.Repetir)
	} else {
		ativo = c.servico.AlternarRepeticao()
	}

	estado, _ := c.servico.ObterEstado(ordemSegura(r))
	mensagem := "Repetição da playlist desativada."
	if ativo {
		mensagem = "Repetição da playlist ativada."
	}

	responderJSON(w, http.StatusOK, RespostaAPI{
		Mensagem: mensagem,
		Playlist: &estado,
	})
}

func (c *ControladorPlaylist) servirAudio(w http.ResponseWriter, r *http.Request) {
	categoria := r.PathValue("categoria")
	arquivo := r.PathValue("arquivo")

	caminho, err := c.servico.ResolverCaminhoAudio(categoria, arquivo)
	if err != nil {
		if errors.Is(err, servicos.ErrCaminhoInvalido) {
			responderErro(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, os.ErrNotExist) {
			responderErro(w, http.StatusNotFound, "arquivo de audio nao encontrado")
			return
		}
		responderErro(w, http.StatusInternalServerError, "erro ao acessar arquivo de audio")
		return
	}

	arquivoDisco, err := os.Open(caminho)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			responderErro(w, http.StatusNotFound, "arquivo de audio nao encontrado")
			return
		}
		responderErro(w, http.StatusInternalServerError, "erro ao abrir arquivo de audio")
		return
	}
	defer arquivoDisco.Close()

	info, err := arquivoDisco.Stat()
	if err != nil || info.IsDir() {
		responderErro(w, http.StatusNotFound, "arquivo de audio nao encontrado")
		return
	}

	// ServeContent com SectionReader oferece suporte nativo a Range Requests para avancar e retroceder na barra de progresso.
	leitor := io.NewSectionReader(arquivoDisco, 0, info.Size())
	http.ServeContent(w, r, info.Name(), info.ModTime(), leitor)
}

func lerID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, servicos.ErrIDInvalido
	}
	return id, nil
}

func ordemSegura(r *http.Request) string {
	if strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("ordem")), "inversa") {
		return "inversa"
	}
	return "normal"
}

func mapearStatusErro(err error) int {
	switch {
	case errors.Is(err, servicos.ErrIDInvalido),
		errors.Is(err, estruturas.ErrDirecaoInvalida),
		errors.Is(err, servicos.ErrPosicaoInvalida),
		errors.Is(err, servicos.ErrOrdemInvalida):
		return http.StatusBadRequest
	case errors.Is(err, estruturas.ErrMusicaNaoEncontrada):
		return http.StatusNotFound
	case errors.Is(err, estruturas.ErrListaVazia),
		errors.Is(err, estruturas.ErrInicioDaLista),
		errors.Is(err, estruturas.ErrFimDaLista):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responderJSON(w, status, RespostaAPI{Erro: mensagem})
}

func responderJSON(w http.ResponseWriter, status int, dados RespostaAPI) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(dados)
}
