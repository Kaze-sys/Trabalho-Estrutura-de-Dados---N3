package controladores

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"gerenciador-playlist/modelos"
	"gerenciador-playlist/servicos"
)

func criarBytesMP3() []byte {
	dados := []byte("ID3\x03\x00\x00\x00\x00\x00\x00")
	return append(dados, bytes.Repeat([]byte{0xFF, 0xFB, 0x90, 0x00}, 24)...)
}

func criarServidorTeste(t *testing.T) (*http.ServeMux, *servicos.ServicoPlaylist, string) {
	t.Helper()
	base := t.TempDir()
	dirDemo := filepath.Join(base, "demonstracao")
	dirUploads := filepath.Join(base, "uploads")

	srv, err := servicos.NovoServicoPlaylist(dirDemo, dirUploads)
	if err != nil {
		t.Fatalf("erro ao criar servico: %v", err)
	}

	mux := http.NewServeMux()
	ctrl := NovoControladorPlaylist(srv)
	ctrl.RegistrarRotas(mux)

	return mux, srv, dirDemo
}

func criarRequisicaoUpload(t *testing.T, url, titulo, artista, posicao, nomeArquivo string, conteudo []byte) *http.Request {
	t.Helper()
	var corpo bytes.Buffer
	escritor := multipart.NewWriter(&corpo)

	_ = escritor.WriteField("titulo", titulo)
	_ = escritor.WriteField("artista", artista)
	if posicao != "" {
		_ = escritor.WriteField("posicao", posicao)
	}

	parte, err := escritor.CreateFormFile("arquivo", nomeArquivo)
	if err != nil {
		t.Fatalf("erro ao criar campo arquivo: %v", err)
	}
	if _, err := parte.Write(conteudo); err != nil {
		t.Fatalf("erro ao escrever arquivo: %v", err)
	}
	if err := escritor.Close(); err != nil {
		t.Fatalf("erro ao fechar multipart: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, url, &corpo)
	req.Header.Set("Content-Type", escritor.FormDataContentType())
	return req
}

func decodificarResposta(t *testing.T, rec *httptest.ResponseRecorder) RespostaAPI {
	t.Helper()
	var resp RespostaAPI
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("erro ao decodificar JSON de resposta: %v", err)
	}
	return resp
}

func TestFluxoCompletoAPI(t *testing.T) {
	mux, _, _ := criarServidorTeste(t)

	// 1. Playlist inicial vazia
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/playlist", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 em GET /api/playlist, obteve %d", rec.Code)
	}
	resp := decodificarResposta(t, rec)
	if resp.Playlist == nil || resp.Playlist.Tamanho != 0 {
		t.Fatalf("esperava playlist vazia")
	}

	// Ordem invalida -> 400
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/playlist?ordem=invalida", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para ordem invalida, obteve %d", rec.Code)
	}

	// 2. Adicionar musica no final e outra no inicio
	rec = httptest.NewRecorder()
	req := criarRequisicaoUpload(t, "/api/musicas", "Musica B", "Artista B", "fim", "b.mp3", criarBytesMP3())
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("esperava 201 ao criar Musica B, obteve %d (%s)", rec.Code, rec.Body.String())
	}
	respB := decodificarResposta(t, rec)

	rec = httptest.NewRecorder()
	req = criarRequisicaoUpload(t, "/api/musicas", "Musica A", "Artista A", "inicio", "a.mp3", criarBytesMP3())
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("esperava 201 ao criar Musica A, obteve %d", rec.Code)
	}
	respA := decodificarResposta(t, rec)

	if respA.Playlist.Tamanho != 2 || respA.Playlist.Musicas[0].Titulo != "Musica A" {
		t.Fatalf("esperava Musica A no inicio da playlist")
	}

	// 3. Visualizacao inversa
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/playlist?ordem=inversa", nil))
	respInv := decodificarResposta(t, rec)
	if respInv.Playlist.Musicas[0].Titulo != "Musica B" || respInv.Playlist.Musicas[1].Titulo != "Musica A" {
		t.Fatalf("ordem inversa incorreta: %+v", respInv.Playlist.Musicas)
	}

	// 4. Selecionar Musica A e avancar para Musica B
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/musicas/"+strconv.Itoa(respA.Musica.ID)+"/selecionar", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao selecionar Musica A, obteve %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/playlist/avancar", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao avancar para Musica B, obteve %d", rec.Code)
	}
	respAv := decodificarResposta(t, rec)
	if respAv.Musica.ID != respB.Musica.ID {
		t.Fatalf("esperava avancar para Musica B")
	}

	// 5. Fim da playlist sem repeticao -> 409 com fimDaPlaylist=true
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/playlist/avancar", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("esperava 409 no fim da playlist sem repeticao, obteve %d", rec.Code)
	}
	respFim := decodificarResposta(t, rec)
	if !respFim.FimDaPlaylist {
		t.Fatalf("esperava fimDaPlaylist=true")
	}

	// 6. Ativar repeticao e avancar -> volta para Musica A com reiniciada=true
	rec = httptest.NewRecorder()
	reqRep := httptest.NewRequest(http.MethodPost, "/api/playlist/repeticao", strings.NewReader(`{"repetir": true}`))
	mux.ServeHTTP(rec, reqRep)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao ativar repeticao, obteve %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/playlist/avancar", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao avancar com repeticao ativa, obteve %d", rec.Code)
	}
	respRein := decodificarResposta(t, rec)
	if !respRein.Reiniciada || respRein.Musica.ID != respA.Musica.ID {
		t.Fatalf("esperava reiniciar em Musica A, obteve %+v", respRein)
	}

	// 7. Reorganizar Musica B para subir -> passa a ser a primeira
	rec = httptest.NewRecorder()
	reqReorg := httptest.NewRequest(http.MethodPost, "/api/musicas/"+strconv.Itoa(respB.Musica.ID)+"/reorganizar", strings.NewReader(`{"direcao":"subir"}`))
	mux.ServeHTTP(rec, reqReorg)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao reorganizar, obteve %d", rec.Code)
	}
	respReorg := decodificarResposta(t, rec)
	if respReorg.Playlist.Musicas[0].ID != respB.Musica.ID {
		t.Fatalf("esperava Musica B na primeira posicao apos subir")
	}

	// 8. Retroceder (Musica A esta na segunda posicao -> volta para Musica B)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/playlist/retroceder", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao retroceder, obteve %d", rec.Code)
	}

	// 9. Remover Musica B
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/musicas/"+strconv.Itoa(respB.Musica.ID), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao remover Musica B, obteve %d", rec.Code)
	}

	// Remover novamente -> 404
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/musicas/"+strconv.Itoa(respB.Musica.ID), nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("esperava 404 ao remover musica ja removida, obteve %d", rec.Code)
	}
}

func TestErrosAPIEServirAudioComRange(t *testing.T) {
	mux, srv, dirDemo := criarServidorTeste(t)

	// Upload com formato invalido -> 400
	rec := httptest.NewRecorder()
	req := criarRequisicaoUpload(t, "/api/musicas", "Teste", "Autor", "fim", "doc.txt", []byte("texto"))
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para arquivo invalido, obteve %d", rec.Code)
	}

	// ID invalido -> 400
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/musicas/abc", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para ID nao numerico, obteve %d", rec.Code)
	}

	// JSON invalido em reorganizar -> 400
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/musicas/1/reorganizar", strings.NewReader("{invalido")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para JSON invalido, obteve %d", rec.Code)
	}

	// Servir audio com suporte a Range Request (206 Partial Content)
	if err := os.WriteFile(filepath.Join(dirDemo, "faixa.mp3"), criarBytesMP3(), 0o644); err != nil {
		t.Fatalf("erro ao criar faixa de teste: %v", err)
	}
	srv.CarregarDemonstracao([]modelos.Musica{{Titulo: "Faixa", Artista: "Autor", Arquivo: "faixa.mp3"}})

	reqRange := httptest.NewRequest(http.MethodGet, "/audio/demonstracao/faixa.mp3", nil)
	reqRange.Header.Set("Range", "bytes=0-9")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, reqRange)
	if rec.Code != http.StatusPartialContent {
		t.Fatalf("esperava 206 Partial Content para Range Request, obteve %d", rec.Code)
	}
	if rec.Body.Len() != 10 {
		t.Fatalf("esperava 10 bytes na resposta parcial, obteve %d", rec.Body.Len())
	}

	// Arquivo inexistente -> 404
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/audio/demonstracao/nao_existe.mp3", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("esperava 404 para audio inexistente, obteve %d", rec.Code)
	}

	// Tentativa de acessar categoria invalida -> 400
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/audio/privado/faixa.mp3", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para categoria invalida, obteve %d", rec.Code)
	}
}
