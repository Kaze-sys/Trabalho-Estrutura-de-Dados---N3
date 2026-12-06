# Gerenciador de Playlist de Música

## Identificação

- **Instituição:** Universidade de Rio Verde – UniRV
- **Curso:** Engenharia de Software
- **Disciplina:** Estrutura de Dados I
- **Professor:** Vinícius Martinez de Oliveira
- **Estrutura de dados:** Lista Duplamente Encadeada (Doubly Linked List)

## Integrantes

| Nome | Matrícula |
|---|---|
| João Pedro Martins Lemes | 25107SFT019 |
| Artur Vinícius Gebrim Lima | 25107SFT026 |
| Marcos Vinicius Pereira Cruvinel | 24207SFT051 |

## 1. Introdução

Este projeto consiste no desenvolvimento de um sistema de gerenciamento de playlist de músicas utilizando a estrutura de dados Lista Duplamente Encadeada.

O sistema permitirá que o usuário adicione, remova, reproduza e navegue entre as músicas de uma playlist, podendo avançar para a próxima faixa ou retornar à anterior.

A escolha dessa estrutura facilita a navegação nos dois sentidos da lista, além de permitir a inserção e remoção de músicas.

## 2. Objetivo

O objetivo do projeto é aplicar os conhecimentos adquiridos na disciplina de Estrutura de Dados I no desenvolvimento de uma aplicação prática, demonstrando o funcionamento de uma lista duplamente encadeada por meio de um gerenciador de playlist de músicas.

### Descrição do Problema

Em um reprodutor de música com playlist dinâmica, o usuário precisa adicionar novas faixas no início ou no final da fila, remover qualquer faixa (inclusive a que está tocando), reorganizar a ordem de reprodução, percorrer a lista nos dois sentidos (avançar e retroceder) e visualizar qual faixa está em reprodução. O problema proposto consiste em modelar e operar esse comportamento utilizando uma **Lista Duplamente Encadeada** implementada manualmente com ponteiros em Go, garantindo integridade das referências em todas as operações e exibindo em tempo real o estado interno da estrutura para fins didáticos.

## 3. Estrutura de Dados

A lista duplamente encadeada é uma estrutura formada por nós, em que cada nó possui um valor e duas referências: uma para o nó anterior e outra para o próximo nó.

Neste projeto, cada nó representa uma música da playlist. Dessa forma, é possível navegar entre as músicas nos dois sentidos, além de realizar operações de inserção e remoção.

A estrutura foi implementada manualmente em Go, utilizando ponteiros, sem utilizar bibliotecas ou coleções prontas que substituam o funcionamento da lista duplamente encadeada.

- **Local da implementação:** `estruturas/lista.go`
- **Estruturas principais:**
  - `No`: armazena `Musica` (`modelos.Musica`), `Anterior *No` e `Proximo *No`.
  - `Lista`: armazena `Inicio *No`, `Fim *No`, `Atual *No` e `Tamanho int`.
- **Integridade da estrutura:** a lista não é circular; `Inicio.Anterior` e `Fim.Proximo` permanecem sempre `nil`. O modo de repetição da playlist é controlado pela lógica da aplicação em `servicos/playlist.go`, retornando o ponteiro `Atual` para `Inicio` ao atingir o final quando a repetição está ativa.
- **Reorganização por ponteiros:** ao mover uma música para cima ou para baixo (`Reorganizar`), os ponteiros `Anterior`, `Proximo`, `Inicio` e `Fim` dos nós envolvidos são reconectados diretamente, sem copiar ou trocar os dados das músicas entre nós.

### Complexidade das Principais Operações

As complexidades abaixo referem-se exclusivamente às operações sobre a lista duplamente encadeada em memória (`estruturas/lista.go`), sem considerar comunicação HTTP, transferência de arquivos ou renderização da interface:

| Operação | Função em Go | Complexidade (Pior Caso) | Observação |
|---|---|---|---|
| Inserção no início | `InserirInicio` | `O(1)` | Atualiza diretamente `Inicio` e `Anterior` |
| Inserção no final | `InserirFim` | `O(1)` | Atualiza diretamente `Fim` e `Proximo` |
| Avançar para próxima música | `Avancar` | `O(1)` | Segue o ponteiro `Atual.Proximo` |
| Retornar à música anterior | `Retroceder` | `O(1)` | Segue o ponteiro `Atual.Anterior` |
| Remoção de nó conhecido | `RemoverNo` | `O(1)` | Reconecta diretamente `no.Anterior` e `no.Proximo` |
| Verificação de vazia / contagem | `EstaVazia`, `Contar` | `O(1)` | Consulta direta a `Tamanho` / `Inicio` |
| Busca por identificador | `Buscar` | `O(n)` | Busca linear a partir de `Inicio` |
| Remoção por identificador | `Remover` | `O(n)` | Busca linear `O(n)` seguida de `RemoverNo` em `O(1)` |
| Seleção por identificador | `SelecionarAtual` | `O(n)` | Busca linear `O(n)` seguida de atribuição `O(1)` |
| Reorganização por identificador | `Reorganizar` | `O(n)` | Busca linear `O(n)` seguida de troca de ponteiros em `O(1)` |
| Percurso normal e inverso | `ListarNormal`, `ListarInverso`, `ListarNos` | `O(n)` | Visita todos os nós via `Proximo` ou `Anterior` |

## 4. Tecnologias Utilizadas

- Go (Golang) — biblioteca padrão (`net/http`, `sync`, `testing`, `net/http/httptest`, `encoding/json`, `io`, `os`, `path/filepath`)
- HTML (HTML5 semântico e HTML Audio API)
- CSS (CSS puro em tema escuro responsivo)
- JavaScript (JavaScript puro e Fetch API)
- Git e GitHub

Não são utilizados frameworks externos, CDNs, bancos de dados ou Docker. Após a instalação do Go e do clone do repositório, o sistema funciona completamente offline.

## 5. Requisitos Funcionais (RF)

| Código | Descrição |
|---|---|
| RF01 | O sistema deve permitir adicionar músicas no início da playlist. |
| RF02 | O sistema deve permitir adicionar músicas no final da playlist. |
| RF03 | O sistema deve permitir remover qualquer música da playlist. |
| RF04 | O sistema deve permitir avançar para a próxima música. |
| RF05 | O sistema deve permitir retornar à música anterior. |
| RF06 | O sistema deve permitir visualizar a playlist na ordem normal. |
| RF07 | O sistema deve permitir visualizar a playlist na ordem inversa. |
| RF08 | O sistema deve permitir reproduzir e pausar músicas. |
| RF09 | O sistema deve permitir reorganizar as músicas da playlist. |
| RF10 | O sistema deve permitir ativar e desativar a repetição da playlist. |
| RF11 | O sistema deve indicar a música atual. |
| RF12 | O sistema deve exibir mensagens de confirmação ou erro durante as operações. |
| RF13 | O sistema deve permitir visualizar os nós e as referências da lista duplamente encadeada. |

## 6. Requisitos Não Funcionais (RNF)

| Código | Descrição |
|---|---|
| RNF01 | O sistema deve possuir uma interface simples e de fácil utilização. |
| RNF02 | A lista duplamente encadeada deve ser implementada manualmente. |
| RNF03 | O código deve ser organizado em módulos, separando a estrutura de dados, a lógica do sistema e a interface. |
| RNF04 | O sistema deve validar as entradas do usuário e tratar possíveis erros. |
| RNF05 | O sistema deve tratar operações com a lista vazia sem apresentar falhas inesperadas. |
| RNF06 | A inserção no início e no final da lista deve possuir complexidade O(1). |
| RNF07 | A navegação entre nós adjacentes deve possuir complexidade O(1). |
| RNF08 | A busca linear de uma música na lista deve possuir complexidade O(n) no pior caso. |
| RNF09 | O sistema deve funcionar em navegadores modernos. |
| RNF10 | O código-fonte deve ser versionado utilizando Git e GitHub. |
| RNF11 | A remoção de um nó conhecido deve possuir complexidade O(1), sem considerar o tempo de busca. |

## 7. Organização dos Arquivos

```text
.
├── main.go                          # Ponto de entrada e configuração do servidor HTTP local
├── go.mod                           # Definição do módulo Go (gerenciador-playlist, Go 1.22+)
├── .gitignore                       # Regras para evitar versionamento de uploads e arquivos locais
├── README.md                        # Documentação completa, manual de usuário e licenças
├── modelos/
│   └── musica.go                    # Struct Musica e validação dos campos obrigatórios
├── estruturas/
│   ├── lista.go                     # Implementação manual da Lista Duplamente Encadeada
│   └── lista_test.go                # Testes unitários e verificação de integridade dos ponteiros
├── servicos/
│   ├── playlist.go                  # Regras da playlist, repetição, uploads seguros e concorrência
│   └── playlist_test.go             # Testes unitários da lógica da playlist e segurança de uploads
├── controladores/
│   ├── playlist.go                  # Endpoints HTTP JSON da API e entrega de áudio com Range Requests
│   └── playlist_test.go             # Testes HTTP de integração utilizando net/http/httptest
├── web/
│   ├── index.html                   # Estrutura semântica da interface web
│   ├── estilo.css                   # Estilização em tema escuro responsivo
│   ├── script.js                    # Fetch API, controle da HTML Audio API e visualização dos nós
│   └── favicon.svg                  # Ícone local da aplicação
└── musicas/
    ├── demonstracao/                # Três músicas instrumentais reais em MP3 (CC BY 4.0)
    │   ├── bossa_antigua.mp3
    │   ├── carefree.mp3
    │   └── electro_cabello.mp3
    └── uploads/                     # Diretório para arquivos enviados pelo usuário (ignorado no Git)
        └── .gitkeep
```

## 8. Manual de Usuário

### 8.1 Pré-requisitos

- **Go (Golang):** versão **1.22 ou superior** (desenvolvido e validado com Go 1.26.4; compatível com qualquer versão a partir da 1.22).
- **Git:** para clonar o repositório.
- **Navegador web moderno:** Chrome, Firefox, Edge ou Safari.

### 8.2 Como instalar o Go

1. Acesse o site oficial do Go: https://go.dev/dl/
2. Baixe o instalador correspondente ao seu sistema operacional (Windows, macOS ou Linux).
3. Conclua a instalação seguindo as instruções do instalador.
4. Abra o terminal e confirme a instalação executando:

```bash
go version
```

### 8.3 Como clonar o repositório e acessar a pasta do projeto

```bash
git clone <URL-DO-REPOSITORIO>
cd <NOME-DA-PASTA-DO-REPOSITORIO>
```

### 8.4 Como executar o sistema

Na raiz do projeto, execute:

```bash
go run .
```

O terminal exibirá uma confirmação semelhante a:

```text
Servidor iniciado em http://localhost:8080 (3 musicas de demonstracao carregadas)
Pressione Ctrl+C para encerrar o servidor.
```

*(Caso a porta `8080` esteja ocupada, é possível informar outra porta com `PORT=8081 go run .`.)*

### 8.5 Endereço para acessar a interface

Com o servidor em execução, abra o navegador e acesse:

```text
http://localhost:8080
```

### 8.6 Como utilizar as funcionalidades

- **Utilizar as músicas de demonstração:** ao iniciar o servidor, três músicas instrumentais reais (`Bossa Antigua`, `Electro Cabello` e `Carefree`) são inseridas automaticamente na playlist utilizando `InserirFim` da lista duplamente encadeada. Basta clicar em **Reproduzir** ou clicar em qualquer faixa da lista.
- **Adicionar músicas:** no cartão **Adicionar Música**, preencha o **Título da música**, o **Artista**, selecione um arquivo de áudio local (`.mp3`, `.wav`, `.ogg` ou `.m4a` de até 15 MB), escolha **Inserir no início** ou **Inserir no final** e clique em **Adicionar à playlist**.
- **Remover músicas:** na seção **Playlist**, clique no botão **Remover** ao lado da faixa desejada. Se ela for a música atual, o ponteiro `Atual` avança para a próxima faixa (ou recua para o novo `Fim` se era a última, ou fica `nil` se a lista ficar vazia).
- **Reproduzir e pausar:** utilize o botão **Reproduzir / Pausar** no cartão **Reprodutor**. Também é possível arrastar a barra de progresso para avançar ou retroceder dentro da faixa, ajustar o volume ou clicar em **Som ativo / Silenciado**.
- **Avançar e retroceder:** clique em **Próxima** para seguir `Atual.Proximo` ou em **Anterior** para seguir `Atual.Anterior`. Os botões são desabilitados automaticamente nos limites da lista quando a operação não está disponível.
- **Selecionar uma música:** clique diretamente sobre o título/artista de qualquer faixa na seção **Playlist** para defini-la como música atual e iniciar a reprodução.
- **Reorganizar músicas:** utilize os botões **Subir** e **Descer** em cada faixa da playlist para movimentar o nó em direção ao início ou ao final da lista por meio do ajuste de ponteiros.
- **Ativar e desativar a repetição:** clique no botão **Repetição: Desativada / Ativada**. Quando ativada, ao encerrar ou avançar a partir da última música, a reprodução retorna à primeira música (`Inicio`) sem tornar a lista circular. Quando desativada, a reprodução é encerrada ao final da última faixa.
- **Visualizar a playlist nos dois sentidos:** na seção **Playlist**, alterne entre **Ordem normal (Início → Fim)** e **Ordem inversa (Fim → Início)**.
- **Visualizar a estrutura de dados:** na seção **Lista Duplamente Encadeada**, acompanhe em tempo real o painel de ponteiros (`Inicio`, `Atual`, `Fim`, `Tamanho`, sentido do `Percurso`), os cartões individuais de cada nó com seus ponteiros reais `Anterior` e `Proximo`, os limites `nil` e a representação linear (`nil <- [Música A] <-> [Música B] <-> [Música C] -> nil`).

### 8.7 Como executar os testes automatizados

Na raiz do projeto, execute:

```bash
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go test -cover ./...
go build ./...
```

### 8.8 Como encerrar o servidor

No terminal onde o servidor está em execução, pressione `Ctrl+C`.

### 8.9 Limitações conhecidas e comportamento dos arquivos

- **Ausência de persistência em memória:** o estado da playlist (músicas cadastradas, ordem após reorganizações, música atual e estado de repetição) é mantido apenas em memória RAM durante a execução do servidor. Ao encerrar e iniciar o sistema novamente, a playlist retorna ao estado inicial com as três músicas de demonstração.
- **Arquivos enviados pelo usuário após o encerramento:** arquivos enviados pelo formulário são gravados localmente em `musicas/uploads/` com nomes sanitizados. Quando uma faixa enviada é removida pela interface, o arquivo correspondente é apagado do disco (sem nunca apagar músicas de `musicas/demonstracao/` nem arquivos compartilhados). Caso o servidor seja encerrado enquanto ainda houver faixas enviadas na playlist, os arquivos permanecem em `musicas/uploads/`, não são recarregados automaticamente na próxima inicialização e permanecem protegidos contra envio acidental ao GitHub pelo `.gitignore`.

## 9. Créditos e Licenças das Músicas de Demonstração

As três faixas instrumentais incluídas em `musicas/demonstracao/` são composições e gravações originais de **Kevin MacLeod** disponibilizadas oficialmente em [Incompetech](https://incompetech.com/) sob a licença **Creative Commons: By Attribution 4.0 International (CC BY 4.0)**, que permite expressamente o uso e a redistribuição dos arquivos mediante atribuição.

### 1. Bossa Antigua
- **Arquivo:** `musicas/demonstracao/bossa_antigua.mp3`
- **Artista / responsável pela gravação:** Kevin MacLeod
- **Fonte original:** Incompetech (Royalty-Free Music Library)
- **Link da fonte:** https://incompetech.com/music/royalty-free/mp3-royaltyfree/Bossa%20Antigua.mp3
- **Licença:** Creative Commons: By Attribution 4.0 International (CC BY 4.0) — https://creativecommons.org/licenses/by/4.0/
- **Créditos exigidos pela licença:**
  `"Bossa Antigua" Kevin MacLeod (incompetech.com) — Licensed under Creative Commons: By Attribution 4.0 License (http://creativecommons.org/licenses/by/4.0/)`

### 2. Electro Cabello
- **Arquivo:** `musicas/demonstracao/electro_cabello.mp3`
- **Artista / responsável pela gravação:** Kevin MacLeod
- **Fonte original:** Incompetech (Royalty-Free Music Library)
- **Link da fonte:** https://incompetech.com/music/royalty-free/mp3-royaltyfree/Electro%20Cabello.mp3
- **Licença:** Creative Commons: By Attribution 4.0 International (CC BY 4.0) — https://creativecommons.org/licenses/by/4.0/
- **Créditos exigidos pela licença:**
  `"Electro Cabello" Kevin MacLeod (incompetech.com) — Licensed under Creative Commons: By Attribution 4.0 License (http://creativecommons.org/licenses/by/4.0/)`

### 3. Carefree
- **Arquivo:** `musicas/demonstracao/carefree.mp3`
- **Artista / responsável pela gravação:** Kevin MacLeod
- **Fonte original:** Incompetech (Royalty-Free Music Library)
- **Link da fonte:** https://incompetech.com/music/royalty-free/mp3-royaltyfree/Carefree.mp3
- **Licença:** Creative Commons: By Attribution 4.0 International (CC BY 4.0) — https://creativecommons.org/licenses/by/4.0/
- **Créditos exigidos pela licença:**
  `"Carefree" Kevin MacLeod (incompetech.com) — Licensed under Creative Commons: By Attribution 4.0 License (http://creativecommons.org/licenses/by/4.0/)`

## 10. Conclusão

Com o desenvolvimento deste projeto, demonstra-se na prática como uma lista duplamente encadeada pode ser utilizada em uma aplicação do mundo real, facilitando o gerenciamento, a reorganização e a navegação bidirecional entre músicas de uma playlist.
