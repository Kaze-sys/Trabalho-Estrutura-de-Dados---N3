package estruturas

import (
	"errors"
	"testing"

	"gerenciador-playlist/modelos"
)

func criarMusicaTeste(id int, titulo string) modelos.Musica {
	return modelos.Musica{
		ID:       id,
		Titulo:   titulo,
		Artista:  "Artista Teste",
		Arquivo:  "faixa.mp3",
		URLAudio: "/audio/uploads/faixa.mp3",
	}
}

func verificarIntegridade(t *testing.T, l *Lista) {
	t.Helper()

	if l.Tamanho == 0 {
		if !l.EstaVazia() {
			t.Fatalf("esperava EstaVazia() == true para tamanho 0")
		}
		if l.Inicio != nil || l.Fim != nil || l.Atual != nil {
			t.Fatalf("lista vazia deveria ter Inicio, Fim e Atual iguais a nil")
		}
		return
	}

	if l.EstaVazia() {
		t.Fatalf("esperava EstaVazia() == false para tamanho %d", l.Tamanho)
	}
	if l.Inicio == nil || l.Fim == nil {
		t.Fatalf("lista nao vazia precisa de Inicio e Fim nao nulos")
	}
	if l.Inicio.Anterior != nil {
		t.Fatalf("Inicio.Anterior deve ser sempre nil")
	}
	if l.Fim.Proximo != nil {
		t.Fatalf("Fim.Proximo deve ser sempre nil")
	}

	visitados := make(map[*No]bool, l.Tamanho)
	contagemNormal := 0
	atualEncontrado := false
	var anterior *No

	for no := l.Inicio; no != nil; no = no.Proximo {
		if visitados[no] {
			t.Fatalf("ciclo indevido detectado no percurso normal")
		}
		visitados[no] = true

		if no.Anterior != anterior {
			t.Fatalf("ponteiro Anterior inconsistente no no ID=%d", no.Musica.ID)
		}
		if no == l.Atual {
			atualEncontrado = true
		}

		anterior = no
		contagemNormal++
		if contagemNormal > l.Tamanho+1 {
			t.Fatalf("percurso normal excedeu o tamanho informado (%d)", l.Tamanho)
		}
	}

	if anterior != l.Fim {
		t.Fatalf("ultimo no alcancado no percurso normal difere de Fim")
	}
	if contagemNormal != l.Tamanho {
		t.Fatalf("contagem normal (%d) difere de Tamanho (%d)", contagemNormal, l.Tamanho)
	}
	if !atualEncontrado {
		t.Fatalf("ponteiro Atual nao pertence a lista")
	}

	visitadosInverso := make(map[*No]bool, l.Tamanho)
	contagemInversa := 0
	var proximo *No

	for no := l.Fim; no != nil; no = no.Anterior {
		if visitadosInverso[no] {
			t.Fatalf("ciclo indevido detectado no percurso inverso")
		}
		visitadosInverso[no] = true

		if no.Proximo != proximo {
			t.Fatalf("ponteiro Proximo inconsistente no no ID=%d", no.Musica.ID)
		}

		proximo = no
		contagemInversa++
		if contagemInversa > l.Tamanho+1 {
			t.Fatalf("percurso inverso excedeu o tamanho informado (%d)", l.Tamanho)
		}
	}

	if proximo != l.Inicio {
		t.Fatalf("ultimo no alcancado no percurso inverso difere de Inicio")
	}
	if contagemInversa != l.Tamanho {
		t.Fatalf("contagem inversa (%d) difere de Tamanho (%d)", contagemInversa, l.Tamanho)
	}
}

func TestNovaListaVazia(t *testing.T) {
	l := NovaLista()
	verificarIntegridade(t, l)

	if l.Contar() != 0 {
		t.Fatalf("esperava contagem 0, obteve %d", l.Contar())
	}
	if len(l.ListarNormal()) != 0 || len(l.ListarInverso()) != 0 {
		t.Fatalf("esperava percursos vazios")
	}
	if len(l.ListarNos(false)) != 0 || len(l.ListarNos(true)) != 0 {
		t.Fatalf("esperava ListarNos vazio")
	}
}

func TestInserirInicioEFim(t *testing.T) {
	l := NovaLista()

	l.InserirFim(criarMusicaTeste(2, "Musica B"))
	verificarIntegridade(t, l)

	l.InserirInicio(criarMusicaTeste(1, "Musica A"))
	verificarIntegridade(t, l)

	l.InserirFim(criarMusicaTeste(3, "Musica C"))
	verificarIntegridade(t, l)

	l.InserirInicio(criarMusicaTeste(0, "Musica Zero"))
	verificarIntegridade(t, l)

	if l.Contar() != 4 {
		t.Fatalf("esperava 4 musicas, obteve %d", l.Contar())
	}

	normais := l.ListarNormal()
	esperadoNormal := []int{0, 1, 2, 3}
	for i, id := range esperadoNormal {
		if normais[i].ID != id {
			t.Fatalf("ordem normal posicao %d: esperava ID %d, obteve %d", i, id, normais[i].ID)
		}
	}

	inversas := l.ListarInverso()
	esperadoInverso := []int{3, 2, 1, 0}
	for i, id := range esperadoInverso {
		if inversas[i].ID != id {
			t.Fatalf("ordem inversa posicao %d: esperava ID %d, obteve %d", i, id, inversas[i].ID)
		}
	}
}

func TestBuscar(t *testing.T) {
	l := NovaLista()
	if l.Buscar(1) != nil {
		t.Fatalf("esperava nil ao buscar em lista vazia")
	}

	l.InserirFim(criarMusicaTeste(10, "Faixa 10"))
	l.InserirFim(criarMusicaTeste(20, "Faixa 20"))
	l.InserirFim(criarMusicaTeste(30, "Faixa 30"))
	verificarIntegridade(t, l)

	encontrado := l.Buscar(20)
	if encontrado == nil || encontrado.Musica.Titulo != "Faixa 20" {
		t.Fatalf("esperava encontrar Faixa 20")
	}

	if l.Buscar(999) != nil {
		t.Fatalf("esperava nil para identificador inexistente")
	}
}

func TestRemocoesEAtualizacaoDoAtual(t *testing.T) {
	t.Run("remover em lista vazia e identificador inexistente", func(t *testing.T) {
		l := NovaLista()
		if _, err := l.Remover(1); !errors.Is(err, ErrListaVazia) {
			t.Fatalf("esperava ErrListaVazia, obteve %v", err)
		}

		l.InserirFim(criarMusicaTeste(1, "A"))
		if _, err := l.Remover(99); !errors.Is(err, ErrMusicaNaoEncontrada) {
			t.Fatalf("esperava ErrMusicaNaoEncontrada, obteve %v", err)
		}
		verificarIntegridade(t, l)
	})

	t.Run("remover unico no", func(t *testing.T) {
		l := NovaLista()
		l.InserirInicio(criarMusicaTeste(1, "Unica"))
		removida, err := l.Remover(1)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if removida.ID != 1 {
			t.Fatalf("esperava ID 1, obteve %d", removida.ID)
		}
		verificarIntegridade(t, l)
	})

	t.Run("remover primeiro no sendo o atual", func(t *testing.T) {
		l := NovaLista()
		l.InserirFim(criarMusicaTeste(1, "A"))
		l.InserirFim(criarMusicaTeste(2, "B"))
		l.InserirFim(criarMusicaTeste(3, "C"))

		if _, err := l.Remover(1); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		verificarIntegridade(t, l)
		if l.Inicio.Musica.ID != 2 || l.Atual.Musica.ID != 2 {
			t.Fatalf("esperava Inicio e Atual iguais a 2")
		}
	})

	t.Run("remover no intermediario sendo o atual", func(t *testing.T) {
		l := NovaLista()
		l.InserirFim(criarMusicaTeste(1, "A"))
		l.InserirFim(criarMusicaTeste(2, "B"))
		l.InserirFim(criarMusicaTeste(3, "C"))
		if _, err := l.SelecionarAtual(2); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if _, err := l.Remover(2); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		verificarIntegridade(t, l)
		if l.Atual.Musica.ID != 3 {
			t.Fatalf("esperava Atual avancar para 3, obteve %d", l.Atual.Musica.ID)
		}
	})

	t.Run("remover ultimo no sendo o atual", func(t *testing.T) {
		l := NovaLista()
		l.InserirFim(criarMusicaTeste(1, "A"))
		l.InserirFim(criarMusicaTeste(2, "B"))
		l.InserirFim(criarMusicaTeste(3, "C"))
		if _, err := l.SelecionarAtual(3); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}

		if _, err := l.Remover(3); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		verificarIntegridade(t, l)
		if l.Fim.Musica.ID != 2 || l.Atual.Musica.ID != 2 {
			t.Fatalf("esperava Fim e Atual iguais a 2")
		}
	})

	t.Run("remover no conhecido em O(1) e tratar no invalido", func(t *testing.T) {
		l := NovaLista()
		noA := l.InserirFim(criarMusicaTeste(1, "A"))
		noB := l.InserirFim(criarMusicaTeste(2, "B"))
		_ = l.InserirFim(criarMusicaTeste(3, "C"))

		if err := l.RemoverNo(nil); !errors.Is(err, ErrMusicaNaoEncontrada) {
			t.Fatalf("esperava ErrMusicaNaoEncontrada para no nil, obteve %v", err)
		}

		if err := l.RemoverNo(noB); err != nil {
			t.Fatalf("erro inesperado ao remover noB: %v", err)
		}
		verificarIntegridade(t, l)

		if err := l.RemoverNo(noB); !errors.Is(err, ErrMusicaNaoEncontrada) {
			t.Fatalf("esperava ErrMusicaNaoEncontrada ao remover no ja desconectado, obteve %v", err)
		}

		if noA.Proximo.Musica.ID != 3 {
			t.Fatalf("esperava noA.Proximo apontar para 3")
		}
	})
}

func TestNavegacaoELimites(t *testing.T) {
	l := NovaLista()

	if _, err := l.Avancar(); !errors.Is(err, ErrListaVazia) {
		t.Fatalf("esperava ErrListaVazia ao avancar lista vazia, obteve %v", err)
	}
	if _, err := l.Retroceder(); !errors.Is(err, ErrListaVazia) {
		t.Fatalf("esperava ErrListaVazia ao retroceder lista vazia, obteve %v", err)
	}
	if _, err := l.IrParaInicio(); !errors.Is(err, ErrListaVazia) {
		t.Fatalf("esperava ErrListaVazia em IrParaInicio, obteve %v", err)
	}

	l.InserirFim(criarMusicaTeste(1, "A"))
	l.InserirFim(criarMusicaTeste(2, "B"))
	l.InserirFim(criarMusicaTeste(3, "C"))
	verificarIntegridade(t, l)

	if _, err := l.Retroceder(); !errors.Is(err, ErrInicioDaLista) {
		t.Fatalf("esperava ErrInicioDaLista no primeiro no, obteve %v", err)
	}

	no, err := l.Avancar()
	if err != nil || no.Musica.ID != 2 {
		t.Fatalf("esperava avancar para 2, obteve %v / %v", no, err)
	}

	no, err = l.Avancar()
	if err != nil || no.Musica.ID != 3 {
		t.Fatalf("esperava avancar para 3, obteve %v / %v", no, err)
	}

	if _, err := l.Avancar(); !errors.Is(err, ErrFimDaLista) {
		t.Fatalf("esperava ErrFimDaLista no ultimo no, obteve %v", err)
	}

	no, err = l.Retroceder()
	if err != nil || no.Musica.ID != 2 {
		t.Fatalf("esperava retroceder para 2, obteve %v / %v", no, err)
	}

	no, err = l.IrParaInicio()
	if err != nil || no.Musica.ID != 1 {
		t.Fatalf("esperava voltar para 1 em IrParaInicio, obteve %v / %v", no, err)
	}
	verificarIntegridade(t, l)
}

func TestSelecionarAtual(t *testing.T) {
	l := NovaLista()
	if _, err := l.SelecionarAtual(1); !errors.Is(err, ErrListaVazia) {
		t.Fatalf("esperava ErrListaVazia, obteve %v", err)
	}

	l.InserirFim(criarMusicaTeste(1, "A"))
	l.InserirFim(criarMusicaTeste(2, "B"))

	if _, err := l.SelecionarAtual(99); !errors.Is(err, ErrMusicaNaoEncontrada) {
		t.Fatalf("esperava ErrMusicaNaoEncontrada, obteve %v", err)
	}

	no, err := l.SelecionarAtual(2)
	if err != nil || no.Musica.ID != 2 || l.Atual != no {
		t.Fatalf("falha ao selecionar musica 2")
	}
	verificarIntegridade(t, l)
}

func TestReorganizarAjustandoPonteiros(t *testing.T) {
	l := NovaLista()
	if err := l.Reorganizar(1, "subir"); !errors.Is(err, ErrListaVazia) {
		t.Fatalf("esperava ErrListaVazia, obteve %v", err)
	}

	noA := l.InserirFim(criarMusicaTeste(1, "A"))
	noB := l.InserirFim(criarMusicaTeste(2, "B"))
	noC := l.InserirFim(criarMusicaTeste(3, "C"))
	_, _ = l.SelecionarAtual(2)
	verificarIntegridade(t, l)

	if err := l.Reorganizar(99, "subir"); !errors.Is(err, ErrMusicaNaoEncontrada) {
		t.Fatalf("esperava ErrMusicaNaoEncontrada, obteve %v", err)
	}
	if err := l.Reorganizar(2, "lado"); !errors.Is(err, ErrDirecaoInvalida) {
		t.Fatalf("esperava ErrDirecaoInvalida, obteve %v", err)
	}
	if err := l.Reorganizar(1, "subir"); !errors.Is(err, ErrInicioDaLista) {
		t.Fatalf("esperava ErrInicioDaLista ao subir primeiro no, obteve %v", err)
	}
	if err := l.Reorganizar(3, "descer"); !errors.Is(err, ErrFimDaLista) {
		t.Fatalf("esperava ErrFimDaLista ao descer ultimo no, obteve %v", err)
	}

	// Subir B (no intermediario -> vira Inicio): [B, A, C]
	if err := l.Reorganizar(2, "subir"); err != nil {
		t.Fatalf("erro ao subir B: %v", err)
	}
	verificarIntegridade(t, l)
	if l.Inicio != noB || l.Inicio.Proximo != noA || l.Fim != noC {
		t.Fatalf("ponteiros dos nos nao foram movidos corretamente ao subir B")
	}
	if l.Atual != noB {
		t.Fatalf("Atual deveria continuar apontando para o mesmo ponteiro noB")
	}

	// Descer A (intermediario -> vira Fim): [B, C, A]
	if err := l.Reorganizar(1, "descer"); err != nil {
		t.Fatalf("erro ao descer A: %v", err)
	}
	verificarIntegridade(t, l)
	if l.Inicio != noB || l.Inicio.Proximo != noC || l.Fim != noA {
		t.Fatalf("ponteiros dos nos nao foram movidos corretamente ao descer A")
	}

	// Lista com apenas dois nos: testa troca direta entre Inicio e Fim
	l2 := NovaLista()
	n1 := l2.InserirFim(criarMusicaTeste(1, "Primeiro"))
	n2 := l2.InserirFim(criarMusicaTeste(2, "Segundo"))
	if err := l2.Reorganizar(1, "descer"); err != nil {
		t.Fatalf("erro ao trocar dois nos: %v", err)
	}
	verificarIntegridade(t, l2)
	if l2.Inicio != n2 || l2.Fim != n1 || l2.Atual != n1 {
		t.Fatalf("esperava n2 como Inicio e n1 como Fim e Atual")
	}
}

func TestListarNos(t *testing.T) {
	l := NovaLista()
	l.InserirFim(criarMusicaTeste(1, "A"))
	l.InserirFim(criarMusicaTeste(2, "B"))
	l.InserirFim(criarMusicaTeste(3, "C"))
	_, _ = l.SelecionarAtual(2)

	normais := l.ListarNos(false)
	if len(normais) != 3 {
		t.Fatalf("esperava 3 nos, obteve %d", len(normais))
	}
	if !normais[0].EhInicio || normais[0].AnteriorID != nil || *normais[0].ProximoID != 2 {
		t.Fatalf("primeiro no com ponteiros incorretos: %+v", normais[0])
	}
	if !normais[1].EhAtual || *normais[1].AnteriorID != 1 || *normais[1].ProximoID != 3 {
		t.Fatalf("no atual com ponteiros incorretos: %+v", normais[1])
	}
	if !normais[2].EhFim || *normais[2].AnteriorID != 2 || normais[2].ProximoID != nil {
		t.Fatalf("ultimo no com ponteiros incorretos: %+v", normais[2])
	}

	inversos := l.ListarNos(true)
	if inversos[0].Musica.ID != 3 || inversos[1].Musica.ID != 2 || inversos[2].Musica.ID != 1 {
		t.Fatalf("percurso inverso em ListarNos incorreto")
	}
}
