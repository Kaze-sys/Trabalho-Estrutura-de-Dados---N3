(() => {
  "use strict";

  const estadoUI = {
    ordem: "normal",
    playlist: null,
    idMusicaCarregada: null,
    urlMusicaCarregada: "",
    arrastandoProgresso: false,
    temporizadorMensagem: null,
  };

  const el = {
    contadorMusicas: document.getElementById("contador-musicas"),
    playlistContador: document.getElementById("playlist-contador"),
    mensagemStatus: document.getElementById("mensagem-status"),

    atualEstado: document.getElementById("atual-estado"),
    atualTitulo: document.getElementById("atual-titulo"),
    atualArtista: document.getElementById("atual-artista"),
    atualOrigem: document.getElementById("atual-origem"),

    audio: document.getElementById("player-audio"),
    tempoAtual: document.getElementById("tempo-atual"),
    tempoDuracao: document.getElementById("tempo-duracao"),
    barraProgresso: document.getElementById("barra-progresso"),

    btnAnterior: document.getElementById("btn-anterior"),
    btnReproduzir: document.getElementById("btn-reproduzir"),
    iconeReproduzir: document.getElementById("icone-reproduzir"),
    iconePausar: document.getElementById("icone-pausar"),
    textoReproduzir: document.getElementById("texto-reproduzir"),
    btnProxima: document.getElementById("btn-proxima"),

    btnRepetir: document.getElementById("btn-repetir"),
    textoRepetir: document.getElementById("texto-repetir"),

    btnSilenciar: document.getElementById("btn-silenciar"),
    iconeVolumeAtivo: document.getElementById("icone-volume-ativo"),
    iconeVolumeMudo: document.getElementById("icone-volume-mudo"),
    textoSilenciar: document.getElementById("texto-silenciar"),
    controleVolume: document.getElementById("controle-volume"),
    valorVolume: document.getElementById("valor-volume"),

    formMusica: document.getElementById("form-musica"),
    campoTitulo: document.getElementById("campo-titulo"),
    campoArtista: document.getElementById("campo-artista"),
    campoArquivo: document.getElementById("campo-arquivo"),
    btnAdicionar: document.getElementById("btn-adicionar"),

    btnOrdemNormal: document.getElementById("btn-ordem-normal"),
    btnOrdemInversa: document.getElementById("btn-ordem-inversa"),
    playlistVazia: document.getElementById("playlist-vazia"),
    listaMusicas: document.getElementById("lista-musicas"),

    ponteiroInicio: document.getElementById("ponteiro-inicio"),
    ponteiroAtual: document.getElementById("ponteiro-atual"),
    ponteiroFim: document.getElementById("ponteiro-fim"),
    ponteiroTamanho: document.getElementById("ponteiro-tamanho"),
    ponteiroPercurso: document.getElementById("ponteiro-percurso"),
    visualizacaoLista: document.getElementById("visualizacao-lista"),
  };

  function iniciar() {
    el.audio.volume = Number(el.controleVolume.value);
    atualizarControlesVolume();
    registrarEventos();
    carregarPlaylist();
  }

  function registrarEventos() {
    el.btnReproduzir.addEventListener("click", alternarReproducao);
    el.btnProxima.addEventListener("click", () => avancarMusica(false));
    el.btnAnterior.addEventListener("click", retrocederMusica);
    el.btnRepetir.addEventListener("click", alternarRepeticao);

    el.btnSilenciar.addEventListener("click", alternarSilenciar);
    el.controleVolume.addEventListener("input", alterarVolume);

    el.barraProgresso.addEventListener("pointerdown", () => {
      estadoUI.arrastandoProgresso = true;
    });
    el.barraProgresso.addEventListener("pointerup", () => {
      estadoUI.arrastandoProgresso = false;
    });
    el.barraProgresso.addEventListener("pointercancel", () => {
      estadoUI.arrastandoProgresso = false;
    });
    el.barraProgresso.addEventListener("input", aoArrastarProgresso);
    el.barraProgresso.addEventListener("change", aplicarPosicaoProgresso);

    el.formMusica.addEventListener("submit", aoEnviarFormulario);

    el.btnOrdemNormal.addEventListener("click", () => alterarOrdem("normal"));
    el.btnOrdemInversa.addEventListener("click", () => alterarOrdem("inversa"));

    el.audio.addEventListener("loadedmetadata", atualizarMetadadosAudio);
    el.audio.addEventListener("timeupdate", atualizarProgressoAudio);
    el.audio.addEventListener("play", () => atualizarEstadoBotaoReproducao());
    el.audio.addEventListener("pause", () => atualizarEstadoBotaoReproducao());
    el.audio.addEventListener("ended", aoFinalizarMusica);
    el.audio.addEventListener("error", aoErroAudio);
  }

  async function requisitarAPI(url, opcoes = {}) {
    let resposta;
    try {
      resposta = await fetch(url, opcoes);
    } catch (_erro) {
      throw new Error("Não foi possível comunicar com o servidor. Verifique se o backend Go está em execução.");
    }

    let dados = {};
    try {
      dados = await resposta.json();
    } catch (_erro) {
      dados = {};
    }

    return {
      ok: resposta.ok,
      status: resposta.status,
      dados,
    };
  }

  async function carregarPlaylist() {
    try {
      const { ok, dados } = await requisitarAPI(`/api/playlist?ordem=${encodeURIComponent(estadoUI.ordem)}`);
      if (!ok) {
        exibirMensagem(dados.erro || "Erro ao carregar a playlist.", "erro");
        return;
      }
      aplicarEstadoPlaylist(dados.playlist, { iniciarReproducao: false });
    } catch (erro) {
      exibirMensagem(erro.message, "erro");
    }
  }

  async function aoEnviarFormulario(evento) {
    evento.preventDefault();

    const titulo = el.campoTitulo.value.trim();
    const artista = el.campoArtista.value.trim();
    const arquivo = el.campoArquivo.files[0];

    if (!titulo || !artista) {
      exibirMensagem("Informe o título e o artista da música.", "erro");
      return;
    }
    if (!arquivo) {
      exibirMensagem("Selecione um arquivo de áudio válido.", "erro");
      return;
    }

    const dadosFormulario = new FormData(el.formMusica);
    el.btnAdicionar.disabled = true;
    el.btnAdicionar.textContent = "Enviando...";

    try {
      const { ok, dados } = await requisitarAPI(
        `/api/musicas?ordem=${encodeURIComponent(estadoUI.ordem)}`,
        {
          method: "POST",
          body: dadosFormulario,
        }
      );

      if (!ok) {
        exibirMensagem(dados.erro || "Não foi possível adicionar a música.", "erro");
        return;
      }

      el.formMusica.reset();
      aplicarEstadoPlaylist(dados.playlist, { iniciarReproducao: false });
      exibirMensagem(dados.mensagem || "Música adicionada com sucesso.", "sucesso");
    } catch (erro) {
      exibirMensagem(erro.message, "erro");
    } finally {
      el.btnAdicionar.disabled = false;
      el.btnAdicionar.textContent = "Adicionar à playlist";
    }
  }

  async function selecionarMusica(id) {
    try {
      const { ok, dados } = await requisitarAPI(
        `/api/musicas/${id}/selecionar?ordem=${encodeURIComponent(estadoUI.ordem)}`,
        { method: "POST" }
      );

      if (!ok) {
        exibirMensagem(dados.erro || "Não foi possível selecionar a música.", "erro");
        return;
      }

      const mesmaFaixa = estadoUI.idMusicaCarregada === id;
      aplicarEstadoPlaylist(dados.playlist, {
        iniciarReproducao: true,
        reiniciarMesmaFaixa: mesmaFaixa && el.audio.ended,
      });
      exibirMensagem(dados.mensagem || "Música selecionada.", "info");
    } catch (erro) {
      exibirMensagem(erro.message, "erro");
    }
  }

  async function removerMusica(id) {
    const estavaTocando = !el.audio.paused && !el.audio.ended;
    const removendoAtual = estadoUI.idMusicaCarregada === id;

    try {
      const { ok, dados } = await requisitarAPI(
        `/api/musicas/${id}?ordem=${encodeURIComponent(estadoUI.ordem)}`,
        { method: "DELETE" }
      );

      if (!ok) {
        exibirMensagem(dados.erro || "Não foi possível remover a música.", "erro");
        return;
      }

      aplicarEstadoPlaylist(dados.playlist, {
        iniciarReproducao: estavaTocando && removendoAtual,
      });
      exibirMensagem(dados.mensagem || "Música removida da playlist.", "sucesso");
    } catch (erro) {
      exibirMensagem(erro.message, "erro");
    }
  }

  async function reorganizarMusica(id, direcao) {
    try {
      const { ok, dados } = await requisitarAPI(
        `/api/musicas/${id}/reorganizar?ordem=${encodeURIComponent(estadoUI.ordem)}`,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ direcao }),
        }
      );

      if (!ok) {
        exibirMensagem(dados.erro || "Não foi possível reorganizar a playlist.", "erro");
        return;
      }

      aplicarEstadoPlaylist(dados.playlist, { iniciarReproducao: false });
      exibirMensagem(dados.mensagem || "Ordem da playlist atualizada.", "sucesso");
    } catch (erro) {
      exibirMensagem(erro.message, "erro");
    }
  }

  async function avancarMusica(automatico) {
    const deveTocar = automatico || !el.audio.paused;

    try {
      const { ok, dados } = await requisitarAPI(
        `/api/playlist/avancar?ordem=${encodeURIComponent(estadoUI.ordem)}`,
        { method: "POST" }
      );

      if (!ok) {
        if (dados.playlist) {
          aplicarEstadoPlaylist(dados.playlist, { iniciarReproducao: false });
        }
        if (dados.fimDaPlaylist) {
          el.audio.pause();
          atualizarEstadoBotaoReproducao("Reprodução concluída");
          exibirMensagem("Fim da playlist alcançado. Ative a repetição para reiniciar automaticamente.", "info");
          return;
        }
        exibirMensagem(dados.erro || "Não foi possível avançar para a próxima música.", "erro");
        return;
      }

      aplicarEstadoPlaylist(dados.playlist, {
        iniciarReproducao: deveTocar,
        reiniciarMesmaFaixa: Boolean(dados.reiniciada),
      });
      exibirMensagem(dados.mensagem || "Avançou para a próxima música.", "info");
    } catch (erro) {
      exibirMensagem(erro.message, "erro");
    }
  }

  async function retrocederMusica() {
    const deveTocar = !el.audio.paused;

    try {
      const { ok, dados } = await requisitarAPI(
        `/api/playlist/retroceder?ordem=${encodeURIComponent(estadoUI.ordem)}`,
        { method: "POST" }
      );

      if (!ok) {
        exibirMensagem(dados.erro || "Não foi possível retornar para a música anterior.", "erro");
        return;
      }

      aplicarEstadoPlaylist(dados.playlist, { iniciarReproducao: deveTocar });
      exibirMensagem(dados.mensagem || "Retornou para a música anterior.", "info");
    } catch (erro) {
      exibirMensagem(erro.message, "erro");
    }
  }

  async function alternarRepeticao() {
    try {
      const { ok, dados } = await requisitarAPI(
        `/api/playlist/repeticao?ordem=${encodeURIComponent(estadoUI.ordem)}`,
        { method: "POST" }
      );

      if (!ok) {
        exibirMensagem(dados.erro || "Não foi possível alterar a repetição.", "erro");
        return;
      }

      aplicarEstadoPlaylist(dados.playlist, { iniciarReproducao: false });
      exibirMensagem(dados.mensagem || "Configuração de repetição atualizada.", "info");
    } catch (erro) {
      exibirMensagem(erro.message, "erro");
    }
  }

  async function alterarOrdem(novaOrdem) {
    if (estadoUI.ordem === novaOrdem) {
      return;
    }

    estadoUI.ordem = novaOrdem;
    atualizarBotoesOrdem();
    await carregarPlaylist();
  }

  function aplicarEstadoPlaylist(estado, opcoes = {}) {
    if (!estado) {
      return;
    }

    estadoUI.playlist = estado;
    estadoUI.ordem = estado.ordem || estadoUI.ordem;

    el.contadorMusicas.textContent = String(estado.tamanho);
    el.playlistContador.textContent = String(estado.tamanho);

    atualizarBotoesOrdem();
    atualizarBotaoRepeticao(estado.repetir);
    atualizarPlayer(estado, opcoes);
    renderizarPlaylist(estado);
    renderizarEstrutura(estado);
  }

  function atualizarPlayer(estado, opcoes) {
    const atual = estado.atual;

    el.btnAnterior.disabled = !estado.podeVoltar;
    el.btnProxima.disabled = !estado.podeAvancar;
    el.btnReproduzir.disabled = !atual;

    if (!atual) {
      el.audio.pause();
      el.audio.removeAttribute("src");
      el.audio.load();
      estadoUI.idMusicaCarregada = null;
      estadoUI.urlMusicaCarregada = "";

      el.atualTitulo.textContent = "Nenhuma música na playlist";
      el.atualArtista.textContent = "Adicione uma faixa para iniciar a reprodução";
      el.atualOrigem.classList.add("oculto");
      el.atualOrigem.textContent = "";

      el.barraProgresso.value = "0";
      el.barraProgresso.disabled = true;
      el.tempoAtual.textContent = "00:00";
      el.tempoDuracao.textContent = "00:00";

      atualizarEstadoBotaoReproducao("Sem música selecionada");
      return;
    }

    el.atualTitulo.textContent = atual.titulo;
    el.atualArtista.textContent = atual.artista;
    el.atualOrigem.textContent = atual.demonstracao ? "Faixa de demonstração" : "Enviada pelo usuário";
    el.atualOrigem.classList.remove("oculto");
    el.barraProgresso.disabled = false;

    const mudouFaixa =
      estadoUI.idMusicaCarregada !== atual.id ||
      estadoUI.urlMusicaCarregada !== atual.urlAudio;

    if (mudouFaixa) {
      estadoUI.idMusicaCarregada = atual.id;
      estadoUI.urlMusicaCarregada = atual.urlAudio;
      el.audio.src = atual.urlAudio;
      el.audio.load();
      el.barraProgresso.value = "0";
      el.tempoAtual.textContent = "00:00";
      el.tempoDuracao.textContent = "00:00";
    } else if (opcoes.reiniciarMesmaFaixa) {
      el.audio.currentTime = 0;
    }

    if (opcoes.iniciarReproducao) {
      reproduzirAudio();
    } else {
      atualizarEstadoBotaoReproducao();
    }
  }

  function alternarReproducao() {
    if (!estadoUI.playlist || !estadoUI.playlist.atual) {
      return;
    }

    if (el.audio.paused) {
      reproduzirAudio();
    } else {
      el.audio.pause();
    }
  }

  function reproduzirAudio() {
    const promessa = el.audio.play();
    if (promessa && typeof promessa.catch === "function") {
      promessa.catch(() => {
        atualizarEstadoBotaoReproducao("Pronta para reproduzir");
        exibirMensagem("Clique em Reproduzir para iniciar o áudio no navegador.", "info");
      });
    }
  }

  function atualizarEstadoBotaoReproducao(rotuloPersonalizado) {
    const temMusica = Boolean(estadoUI.playlist && estadoUI.playlist.atual);
    const reproduzindo = temMusica && !el.audio.paused && !el.audio.ended;

    el.iconeReproduzir.classList.toggle("oculto", reproduzindo);
    el.iconePausar.classList.toggle("oculto", !reproduzindo);
    el.textoReproduzir.textContent = reproduzindo ? "Pausar" : "Reproduzir";
    el.btnReproduzir.setAttribute("aria-label", reproduzindo ? "Pausar música" : "Reproduzir música");

    el.atualEstado.classList.toggle("reproduzindo", reproduzindo);
    if (typeof rotuloPersonalizado === "string" && rotuloPersonalizado !== "") {
      el.atualEstado.textContent = rotuloPersonalizado;
    } else if (!temMusica) {
      el.atualEstado.textContent = "Sem música selecionada";
    } else if (reproduzindo) {
      el.atualEstado.textContent = "Reproduzindo";
    } else if (el.audio.currentTime > 0) {
      el.atualEstado.textContent = "Pausada";
    } else {
      el.atualEstado.textContent = "Pronta para reproduzir";
    }
  }

  function atualizarMetadadosAudio() {
    if (Number.isFinite(el.audio.duration)) {
      el.tempoDuracao.textContent = formatarTempo(el.audio.duration);
    }
  }

  function atualizarProgressoAudio() {
    if (estadoUI.arrastandoProgresso) {
      return;
    }

    const duracao = el.audio.duration;
    const atual = el.audio.currentTime;
    el.tempoAtual.textContent = formatarTempo(atual);

    if (Number.isFinite(duracao) && duracao > 0) {
      el.tempoDuracao.textContent = formatarTempo(duracao);
      el.barraProgresso.value = String((atual / duracao) * 100);
    } else {
      el.barraProgresso.value = "0";
    }
  }

  function aoArrastarProgresso() {
    const duracao = el.audio.duration;
    if (Number.isFinite(duracao) && duracao > 0) {
      const novoTempo = (Number(el.barraProgresso.value) / 100) * duracao;
      el.tempoAtual.textContent = formatarTempo(novoTempo);
    }
  }

  function aplicarPosicaoProgresso() {
    estadoUI.arrastandoProgresso = false;
    const duracao = el.audio.duration;
    if (Number.isFinite(duracao) && duracao > 0) {
      el.audio.currentTime = (Number(el.barraProgresso.value) / 100) * duracao;
    }
  }

  function aoFinalizarMusica() {
    avancarMusica(true);
  }

  function aoErroAudio() {
    if (!estadoUI.urlMusicaCarregada) {
      return;
    }
    atualizarEstadoBotaoReproducao("Erro de reprodução");
    exibirMensagem("Não foi possível reproduzir este arquivo de áudio no navegador.", "erro");
  }

  function alterarVolume() {
    const volume = Number(el.controleVolume.value);
    el.audio.volume = volume;
    if (volume > 0 && el.audio.muted) {
      el.audio.muted = false;
    }
    atualizarControlesVolume();
  }

  function alternarSilenciar() {
    el.audio.muted = !el.audio.muted;
    atualizarControlesVolume();
  }

  function atualizarControlesVolume() {
    const silenciado = el.audio.muted || el.audio.volume === 0;
    const percentual = silenciado ? 0 : Math.round(el.audio.volume * 100);

    el.iconeVolumeAtivo.classList.toggle("oculto", silenciado);
    el.iconeVolumeMudo.classList.toggle("oculto", !silenciado);
    el.btnSilenciar.setAttribute("aria-pressed", String(silenciado));
    el.btnSilenciar.setAttribute("aria-label", silenciado ? "Ativar som" : "Silenciar áudio");
    el.textoSilenciar.textContent = silenciado ? "Silenciado" : "Som ativo";
    el.valorVolume.textContent = `${percentual}%`;
  }

  function atualizarBotaoRepeticao(ativo) {
    el.btnRepetir.classList.toggle("ativo", ativo);
    el.btnRepetir.setAttribute("aria-pressed", String(ativo));
    el.textoRepetir.textContent = ativo ? "Repetição: Ativada" : "Repetição: Desativada";
  }

  function atualizarBotoesOrdem() {
    const normal = estadoUI.ordem === "normal";
    el.btnOrdemNormal.classList.toggle("ativo", normal);
    el.btnOrdemNormal.setAttribute("aria-pressed", String(normal));
    el.btnOrdemInversa.classList.toggle("ativo", !normal);
    el.btnOrdemInversa.setAttribute("aria-pressed", String(!normal));
  }

  function renderizarPlaylist(estado) {
    el.listaMusicas.textContent = "";
    const nos = Array.isArray(estado.nos) ? estado.nos : [];

    if (nos.length === 0) {
      el.playlistVazia.classList.remove("oculto");
      return;
    }

    el.playlistVazia.classList.add("oculto");

    for (const no of nos) {
      const musica = no.musica;
      const item = document.createElement("li");
      item.className = no.ehAtual ? "item-musica atual" : "item-musica";

      const principal = document.createElement("div");
      principal.className = "item-musica-principal";

      const btnSelecionar = document.createElement("button");
      btnSelecionar.type = "button";
      btnSelecionar.className = "botao-selecionar-faixa";
      btnSelecionar.setAttribute("aria-label", `Selecionar e reproduzir ${musica.titulo} de ${musica.artista}`);
      btnSelecionar.addEventListener("click", () => selecionarMusica(musica.id));

      const idSpan = document.createElement("span");
      idSpan.className = "item-musica-id";
      idSpan.textContent = `#${musica.id}`;

      const info = document.createElement("div");
      info.className = "item-musica-info";

      const titulo = document.createElement("span");
      titulo.className = "item-musica-titulo";
      titulo.textContent = musica.titulo;

      const artista = document.createElement("span");
      artista.className = "item-musica-artista";
      artista.textContent = musica.artista;

      info.append(titulo, artista);
      btnSelecionar.append(idSpan, info);

      const badges = document.createElement("div");
      badges.className = "item-musica-badges";
      if (no.ehAtual) {
        badges.append(criarBadge("Atual", "badge-atual"));
      }
      if (no.ehInicio) {
        badges.append(criarBadge("Inicio", "badge-inicio"));
      }
      if (no.ehFim) {
        badges.append(criarBadge("Fim", "badge-fim"));
      }
      if (musica.demonstracao) {
        badges.append(criarBadge("Demo", ""));
      }

      principal.append(btnSelecionar, badges);

      const acoes = document.createElement("div");
      acoes.className = "item-musica-acoes";

      const btnSubir = document.createElement("button");
      btnSubir.type = "button";
      btnSubir.className = "botao botao-pequeno";
      btnSubir.textContent = "Subir";
      btnSubir.disabled = no.ehInicio;
      btnSubir.setAttribute("aria-label", `Mover ${musica.titulo} para o inicio da playlist`);
      btnSubir.addEventListener("click", () => reorganizarMusica(musica.id, "subir"));

      const btnDescer = document.createElement("button");
      btnDescer.type = "button";
      btnDescer.className = "botao botao-pequeno";
      btnDescer.textContent = "Descer";
      btnDescer.disabled = no.ehFim;
      btnDescer.setAttribute("aria-label", `Mover ${musica.titulo} para o final da playlist`);
      btnDescer.addEventListener("click", () => reorganizarMusica(musica.id, "descer"));

      const btnRemover = document.createElement("button");
      btnRemover.type = "button";
      btnRemover.className = "botao botao-pequeno botao-perigo";
      btnRemover.textContent = "Remover";
      btnRemover.setAttribute("aria-label", `Remover ${musica.titulo} da playlist`);
      btnRemover.addEventListener("click", () => removerMusica(musica.id));

      acoes.append(btnSubir, btnDescer, btnRemover);
      item.append(principal, acoes);
      el.listaMusicas.append(item);
    }
  }

  function renderizarEstrutura(estado) {
    const nos = Array.isArray(estado.nos) ? estado.nos : [];
    const inverso = estado.ordem === "inversa";

    const noInicio = nos.find((item) => item.ehInicio) || null;
    const noFim = nos.find((item) => item.ehFim) || null;
    const noAtual = nos.find((item) => item.ehAtual) || null;

    el.ponteiroInicio.textContent = formatarReferenciaResumo(noInicio);
    el.ponteiroAtual.textContent = formatarReferenciaResumo(noAtual);
    el.ponteiroFim.textContent = formatarReferenciaResumo(noFim);
    el.ponteiroTamanho.textContent = String(estado.tamanho);
    el.ponteiroPercurso.textContent = inverso
      ? "Percurso: Fim → Início"
      : "Percurso: Início → Fim";

    el.visualizacaoLista.textContent = "";

    if (nos.length === 0) {
      const vazio = document.createElement("p");
      vazio.className = "estado-vazio";
      vazio.textContent = "Lista vazia: Inicio = nil | Fim = nil | Atual = nil";
      el.visualizacaoLista.append(vazio);
      return;
    }

    const cadeia = document.createElement("div");
    cadeia.className = "cadeia-nos";

    cadeia.append(criarBlocoNil());
    cadeia.append(criarSetaLigacao("←", inverso ? "Proximo" : "Anterior"));

    nos.forEach((no, indice) => {
      cadeia.append(criarCartaoNo(no));
      if (indice < nos.length - 1) {
        cadeia.append(criarSetaLigacao("⇄", inverso ? "Proximo / Anterior" : "Anterior / Proximo"));
      }
    });

    cadeia.append(criarSetaLigacao("→", inverso ? "Anterior" : "Proximo"));
    cadeia.append(criarBlocoNil());

    const resumoTextual = document.createElement("p");
    resumoTextual.className = "resumo-textual-cadeia";
    resumoTextual.textContent = construirResumoTextualCadeia(nos, inverso);

    el.visualizacaoLista.append(cadeia, resumoTextual);
  }

  function formatarReferenciaResumo(no) {
    if (!no || !no.musica) {
      return "nil";
    }
    return `#${no.musica.id} — ${no.musica.titulo}`;
  }

  function formatarPonteiroNo(id, titulo) {
    if (id === null || id === undefined) {
      return "nil";
    }
    return `#${id} (${titulo})`;
  }

  function criarBlocoNil() {
    const bloco = document.createElement("div");
    bloco.className = "no-nil";
    bloco.textContent = "nil";
    return bloco;
  }

  function criarSetaLigacao(simbolo, rotulo) {
    const seta = document.createElement("div");
    seta.className = "seta-ligacao";
    seta.setAttribute("aria-hidden", "true");

    const simboloEl = document.createElement("span");
    simboloEl.className = "seta-simbolo";
    simboloEl.textContent = simbolo;

    const rotuloEl = document.createElement("span");
    rotuloEl.className = "seta-rotulo";
    rotuloEl.textContent = rotulo;

    seta.append(simboloEl, rotuloEl);
    return seta;
  }

  function criarCartaoNo(no) {
    const cartao = document.createElement("article");
    cartao.className = no.ehAtual ? "no-card no-atual" : "no-card";

    const topo = document.createElement("div");
    topo.className = "no-topo";

    const idEl = document.createElement("span");
    idEl.className = "no-id";
    idEl.textContent = `Nó #${no.musica.id}`;

    const etiquetas = document.createElement("div");
    etiquetas.className = "no-etiquetas";
    if (no.ehInicio) {
      etiquetas.append(criarBadge("Inicio", "badge-inicio"));
    }
    if (no.ehAtual) {
      etiquetas.append(criarBadge("Atual", "badge-atual"));
    }
    if (no.ehFim) {
      etiquetas.append(criarBadge("Fim", "badge-fim"));
    }

    topo.append(idEl, etiquetas);

    const corpo = document.createElement("div");
    corpo.className = "no-corpo";

    const titulo = document.createElement("p");
    titulo.className = "no-titulo";
    titulo.textContent = no.musica.titulo;
    titulo.title = no.musica.titulo;

    const artista = document.createElement("p");
    artista.className = "no-artista";
    artista.textContent = no.musica.artista;
    artista.title = no.musica.artista;

    corpo.append(titulo, artista);

    const ponteiros = document.createElement("div");
    ponteiros.className = "no-ponteiros";

    ponteiros.append(
      criarLinhaPonteiro("Anterior:", formatarPonteiroNo(no.anteriorId, no.anteriorTitulo)),
      criarLinhaPonteiro("Proximo:", formatarPonteiroNo(no.proximoId, no.proximoTitulo))
    );

    cartao.append(topo, corpo, ponteiros);
    return cartao;
  }

  function criarLinhaPonteiro(rotulo, valor) {
    const linha = document.createElement("div");
    linha.className = "no-ponteiro-linha";

    const rotuloEl = document.createElement("span");
    rotuloEl.textContent = rotulo;

    const valorEl = document.createElement("span");
    valorEl.textContent = valor;
    valorEl.title = valor;

    linha.append(rotuloEl, valorEl);
    return linha;
  }

  function construirResumoTextualCadeia(nos, inverso) {
    const partes = nos.map((no) => `[${no.musica.titulo}]`);
    const base = `nil <- ${partes.join(" <-> ")} -> nil`;
    if (inverso) {
      return `${base}  (percurso inverso: Fim -> Inicio)`;
    }
    return base;
  }

  function criarBadge(texto, classeExtra) {
    const span = document.createElement("span");
    span.className = classeExtra ? `badge ${classeExtra}` : "badge";
    span.textContent = texto;
    return span;
  }

  function formatarTempo(segundos) {
    if (!Number.isFinite(segundos) || segundos < 0) {
      return "00:00";
    }
    const total = Math.floor(segundos);
    const min = Math.floor(total / 60);
    const seg = total % 60;
    return `${String(min).padStart(2, "0")}:${String(seg).padStart(2, "0")}`;
  }

  function exibirMensagem(texto, tipo = "info") {
    el.mensagemStatus.textContent = texto;
    el.mensagemStatus.className = `mensagem-status ${tipo}`;

    if (estadoUI.temporizadorMensagem) {
      clearTimeout(estadoUI.temporizadorMensagem);
    }
    estadoUI.temporizadorMensagem = setTimeout(() => {
      el.mensagemStatus.classList.add("oculto");
    }, 5000);
  }

  document.addEventListener("DOMContentLoaded", iniciar);
})();
