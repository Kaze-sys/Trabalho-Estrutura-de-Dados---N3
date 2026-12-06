package estruturas

import (
	"errors"

	"gerenciador-playlist/modelos"
)

var (
	ErrListaVazia          = errors.New("a playlist esta vazia")
	ErrMusicaNaoEncontrada = errors.New("musica nao encontrada na playlist")
	ErrInicioDaLista       = errors.New("ja esta na primeira musica da playlist")
	ErrFimDaLista          = errors.New("ja esta na ultima musica da playlist")
	ErrDirecaoInvalida     = errors.New("direcao de reorganizacao invalida: utilize subir ou descer")
)

type No struct {
	Musica   modelos.Musica
	Anterior *No
	Proximo  *No
}

type Lista struct {
	Inicio  *No
	Fim     *No
	Atual   *No
	Tamanho int
}

type InfoNo struct {
	Musica         modelos.Musica `json:"musica"`
	AnteriorID     *int           `json:"anteriorId"`
	AnteriorTitulo string         `json:"anteriorTitulo"`
	ProximoID      *int           `json:"proximoId"`
	ProximoTitulo  string         `json:"proximoTitulo"`
	EhInicio       bool           `json:"ehInicio"`
	EhFim          bool           `json:"ehFim"`
	EhAtual        bool           `json:"ehAtual"`
}

func NovaLista() *Lista {
	return &Lista{}
}

func (l *Lista) EstaVazia() bool {
	return l.Tamanho == 0 || l.Inicio == nil
}

func (l *Lista) Contar() int {
	return l.Tamanho
}

// InserirInicio adiciona um novo no no inicio da lista em O(1).
func (l *Lista) InserirInicio(musica modelos.Musica) *No {
	novo := &No{Musica: musica}

	if l.EstaVazia() {
		l.Inicio = novo
		l.Fim = novo
		l.Atual = novo
		l.Tamanho = 1
		return novo
	}

	novo.Proximo = l.Inicio
	l.Inicio.Anterior = novo
	l.Inicio = novo
	if l.Atual == nil {
		l.Atual = novo
	}
	l.Tamanho++
	return novo
}

// InserirFim adiciona um novo no no final da lista em O(1).
func (l *Lista) InserirFim(musica modelos.Musica) *No {
	novo := &No{Musica: musica}

	if l.EstaVazia() {
		l.Inicio = novo
		l.Fim = novo
		l.Atual = novo
		l.Tamanho = 1
		return novo
	}

	novo.Anterior = l.Fim
	l.Fim.Proximo = novo
	l.Fim = novo
	if l.Atual == nil {
		l.Atual = novo
	}
	l.Tamanho++
	return novo
}

// Buscar percorre a lista a partir do inicio em O(n) no pior caso.
func (l *Lista) Buscar(id int) *No {
	for no := l.Inicio; no != nil; no = no.Proximo {
		if no.Musica.ID == id {
			return no
		}
	}
	return nil
}

// RemoverNo desconecta um no conhecido da lista em O(1).
func (l *Lista) RemoverNo(no *No) error {
	if l.EstaVazia() {
		return ErrListaVazia
	}
	if no == nil {
		return ErrMusicaNaoEncontrada
	}
	if no != l.Inicio && no.Anterior == nil {
		return ErrMusicaNaoEncontrada
	}

	switch {
	case no == l.Inicio && no == l.Fim:
		l.Inicio = nil
		l.Fim = nil
		l.Atual = nil
	case no == l.Inicio:
		l.Inicio = no.Proximo
		l.Inicio.Anterior = nil
		if l.Atual == no {
			l.Atual = l.Inicio
		}
	case no == l.Fim:
		l.Fim = no.Anterior
		l.Fim.Proximo = nil
		if l.Atual == no {
			l.Atual = l.Fim
		}
	default:
		no.Anterior.Proximo = no.Proximo
		no.Proximo.Anterior = no.Anterior
		if l.Atual == no {
			l.Atual = no.Proximo
		}
	}

	no.Anterior = nil
	no.Proximo = nil
	l.Tamanho--
	return nil
}

// Remover localiza o no pelo identificador e o remove da lista.
func (l *Lista) Remover(id int) (modelos.Musica, error) {
	if l.EstaVazia() {
		return modelos.Musica{}, ErrListaVazia
	}

	no := l.Buscar(id)
	if no == nil {
		return modelos.Musica{}, ErrMusicaNaoEncontrada
	}

	musica := no.Musica
	if err := l.RemoverNo(no); err != nil {
		return modelos.Musica{}, err
	}
	return musica, nil
}

func (l *Lista) SelecionarAtual(id int) (*No, error) {
	if l.EstaVazia() {
		return nil, ErrListaVazia
	}

	no := l.Buscar(id)
	if no == nil {
		return nil, ErrMusicaNaoEncontrada
	}

	l.Atual = no
	return no, nil
}

// Avancar move o ponteiro Atual para o proximo no em O(1).
func (l *Lista) Avancar() (*No, error) {
	if l.EstaVazia() {
		return nil, ErrListaVazia
	}
	if l.Atual == nil {
		l.Atual = l.Inicio
		return l.Atual, nil
	}
	if l.Atual.Proximo == nil {
		return nil, ErrFimDaLista
	}

	l.Atual = l.Atual.Proximo
	return l.Atual, nil
}

// Retroceder move o ponteiro Atual para o no anterior em O(1).
func (l *Lista) Retroceder() (*No, error) {
	if l.EstaVazia() {
		return nil, ErrListaVazia
	}
	if l.Atual == nil {
		l.Atual = l.Fim
		return l.Atual, nil
	}
	if l.Atual.Anterior == nil {
		return nil, ErrInicioDaLista
	}

	l.Atual = l.Atual.Anterior
	return l.Atual, nil
}

func (l *Lista) IrParaInicio() (*No, error) {
	if l.EstaVazia() {
		return nil, ErrListaVazia
	}
	l.Atual = l.Inicio
	return l.Atual, nil
}

func (l *Lista) ListarNormal() []modelos.Musica {
	resultado := make([]modelos.Musica, 0, l.Tamanho)
	for no := l.Inicio; no != nil; no = no.Proximo {
		resultado = append(resultado, no.Musica)
	}
	return resultado
}

func (l *Lista) ListarInverso() []modelos.Musica {
	resultado := make([]modelos.Musica, 0, l.Tamanho)
	for no := l.Fim; no != nil; no = no.Anterior {
		resultado = append(resultado, no.Musica)
	}
	return resultado
}

// Reorganizar move o no uma posicao para cima ou para baixo ajustando apenas ponteiros.
func (l *Lista) Reorganizar(id int, direcao string) error {
	if l.EstaVazia() {
		return ErrListaVazia
	}

	no := l.Buscar(id)
	if no == nil {
		return ErrMusicaNaoEncontrada
	}

	switch direcao {
	case "subir":
		if no.Anterior == nil {
			return ErrInicioDaLista
		}
		l.trocarAdjacentes(no.Anterior, no)
		return nil
	case "descer":
		if no.Proximo == nil {
			return ErrFimDaLista
		}
		l.trocarAdjacentes(no, no.Proximo)
		return nil
	default:
		return ErrDirecaoInvalida
	}
}

// trocarAdjacentes inverte a ordem de dois nos vizinhos (a seguido de b) via ponteiros.
func (l *Lista) trocarAdjacentes(a, b *No) {
	anteriorA := a.Anterior
	proximoB := b.Proximo

	if anteriorA != nil {
		anteriorA.Proximo = b
	} else {
		l.Inicio = b
	}

	if proximoB != nil {
		proximoB.Anterior = a
	} else {
		l.Fim = a
	}

	b.Anterior = anteriorA
	b.Proximo = a
	a.Anterior = b
	a.Proximo = proximoB
}

func (l *Lista) ListarNos(inverso bool) []InfoNo {
	resultado := make([]InfoNo, 0, l.Tamanho)

	var no *No
	if inverso {
		no = l.Fim
	} else {
		no = l.Inicio
	}

	for no != nil {
		info := InfoNo{
			Musica:   no.Musica,
			EhInicio: no == l.Inicio,
			EhFim:    no == l.Fim,
			EhAtual:  no == l.Atual,
		}

		if no.Anterior != nil {
			id := no.Anterior.Musica.ID
			info.AnteriorID = &id
			info.AnteriorTitulo = no.Anterior.Musica.Titulo
		}

		if no.Proximo != nil {
			id := no.Proximo.Musica.ID
			info.ProximoID = &id
			info.ProximoTitulo = no.Proximo.Musica.Titulo
		}

		resultado = append(resultado, info)

		if inverso {
			no = no.Anterior
		} else {
			no = no.Proximo
		}
	}

	return resultado
}
