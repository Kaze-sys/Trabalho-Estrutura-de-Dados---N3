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
| João Pedro Martins Lemes | A preencher |
| Artur Vinícius Gebrim Lima | A preencher |
| Marcos Vinicius Pereira Cruvinel | 24207SFT051 |

## 1. Introdução

Este projeto consiste no desenvolvimento de um sistema de gerenciamento de playlist de músicas utilizando a estrutura de dados Lista Duplamente Encadeada.

O sistema permitirá que o usuário adicione, remova, reproduza e navegue entre as músicas de uma playlist, podendo avançar para a próxima faixa ou retornar à anterior.

A escolha dessa estrutura facilita a navegação nos dois sentidos da lista, além de permitir a inserção e remoção de músicas.

## 2. Objetivo

O objetivo do projeto é aplicar os conhecimentos adquiridos na disciplina de Estrutura de Dados I no desenvolvimento de uma aplicação prática, demonstrando o funcionamento de uma lista duplamente encadeada por meio de um gerenciador de playlist de músicas.

## 3. Estrutura de Dados

A lista duplamente encadeada é uma estrutura formada por nós, em que cada nó possui um valor e duas referências: uma para o nó anterior e outra para o próximo nó.

Neste projeto, cada nó representa uma música da playlist. Dessa forma, é possível navegar entre as músicas nos dois sentidos, além de realizar operações de inserção e remoção.

A estrutura será implementada manualmente em Go, utilizando ponteiros, sem utilizar bibliotecas ou coleções prontas que substituam o funcionamento da lista duplamente encadeada.

## 4. Tecnologias Utilizadas

- Go (Golang)
- HTML
- CSS
- JavaScript
- Git e GitHub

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

## 7. Manual de Usuário

O manual de usuário será concluído após o desenvolvimento do sistema, contendo as instruções de instalação, execução e utilização das funcionalidades.

## 8. Créditos e Licenças das Músicas de Demonstração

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

## 9. Conclusão

Com o desenvolvimento deste projeto, espera-se demonstrar na prática como uma lista duplamente encadeada pode ser utilizada em uma aplicação do mundo real, facilitando o gerenciamento e a navegação entre músicas de uma playlist.
