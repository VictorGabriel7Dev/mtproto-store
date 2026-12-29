<!--
  ======================================================================
   mtproto-store  ::  Telegram as unlimited object storage over MTProto
   A single self-contained CLI: log in, upload, download, list, verify,
   split and optionally encrypt, over the native MTProto protocol.

   Copyright (C) 2026  Ash (@ash-iir) & VictorGabriel7Dev
   SPDX-License-Identifier: AGPL-3.0-or-later

   Originally authored by @ash-iir; full credit for the original work
   goes to its author. Packaged and maintained by VictorGabriel7Dev.

   Free software under the GNU AGPL v3 or later. NETWORK COPYLEFT: run a
   modified version, even as a service, and you MUST offer its source.

   Site      : https://victorgabriel.dev
   Project   : https://victorgabriel.dev/projetos/mtproto-store/
   Source    : https://github.com/VictorGabriel7Dev/mtproto-store
   GitHub    : @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
   Telegram  : @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
   Discord   : @VictorGabriel.dev https://discord.com/users/1481407654458036265
   LinkedIn  : in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
   Instagram : @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
   WhatsApp  : @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
   E-mail    : contato@victorgabriel.dev
  ======================================================================
-->

# mtproto-store

*Use o Telegram como armazenamento de objetos ilimitado e em chunks sobre o protocolo nativo MTProto, na forma de um único binário de CLI auto-contido.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | Português | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Sem Python, sem bot API, sem runtime externo. Um único binário Go estático que faz login em uma conta de usuário do Telegram sobre MTProto e armazena arquivos arbitrários como uploads em chunks em um canal privado.

## O que faz

- Faz login em uma **conta de usuário** do Telegram (número de telefone -> código de login -> senha 2FA opcional), emulando o cliente oficial Telegram Desktop, o que mantém as sessões estáveis e evita conflitos de logout com outros clientes.
- Armazena arquivos arbitrários como **uploads em chunks** em um canal privado, contornando os limites de tamanho dos bots. Cada documento armazenado comporta até 1999 MiB, e arquivos maiores são divididos automaticamente.
- Cria ou reutiliza seu próprio **canal de armazenamento** privado, marcado com um sufixo configurável, e escolhe apenas canais criados pela sua conta (ou o que você fixar com `--channel-id`).
- Divide arquivos **de qualquer tamanho** em vários documentos ligados por um manifesto, de modo que o teto por arquivo nunca limite um único objeto, e as partes são remontadas e verificadas quanto à integridade no download.
- Verifica a integridade com um **sha256** armazenado, checado automaticamente no download, e um comando `verify` reconfere um objeto armazenado sem gravá-lo em disco.
- **Criptografia do lado do cliente** opcional com [age](https://age-encryption.org) (opcional, desligada por padrão), mantendo os payloads privados em relação ao servidor.
- Faz **streaming** de um objeto direto do stdin (`upload --stdin`) ou para o stdout (`download --stdout`), para que um produtor ou consumidor passe dados arbitrariamente grandes pelo `tar` sem gravar antes o objeto inteiro em disco (um upload mantém uma parte por vez no diretório de estado).
- Lista os itens armazenados, resiste ao throttling de FLOOD_WAIT e imprime JSON legível por máquina no stdout (saída diferente de zero em caso de erro) para facilitar a automação.

Construído sobre [`gotd/td`](https://github.com/gotd/td) (MTProto puro em Go).

## Instalação

Baixe um binário pré-compilado para a sua plataforma a partir do [release mais recente](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), para Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) e Windows (amd64, arm64), e cada release também inclui `SHA256SUMS.txt`. Os binários Linux estáticos também rodam no Android. Ou compile a partir do código-fonte (abaixo).

## Compilação

Requer Go 1.26 ou posterior.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` remove os símbolos de debug e as tabelas DWARF (de cerca de 23 MB para 16 MB). Ele faz cross-compile estaticamente para qualquer alvo (sem CGO), e os mesmos binários Linux estáticos rodam no Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Tamanho do binário

| Build | Tamanho (uma arch) |
|---|---|
| padrão (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| o acima, depois `upx --best --lzma` | ~5-6 MB |

A stack MTProto (`gotd/td` mais um resolvedor de camuflagem TLS que imita o Telegram Desktop) é o grosso do tamanho. O CI comprime os binários de release para Linux com **UPX**, que se autoextrai na inicialização com overhead insignificante. Os binários para macOS e Windows são publicados sem compressão. Se você preferir não distribuir binários empacotados, o build `-s -w` descomprimido é a alternativa.

## Uso

Todo comando imprime um único objeto JSON no stdout (`"ok": true | false`), exceto `download --stdout`, que escreve o próprio objeto.

| Comando | Propósito |
|---|---|
| `send-code --phone <number>` | Inicia o login, o Telegram envia o código de login |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Completa o login |
| `bot-login --token <token>` | Faz login como bot (limitado) |
| `check-auth` (alias `status`) | Informa o estado de autenticação |
| `init-storage [--title <title>] [--channel-id <id>]` | Cria ou reutiliza o canal de armazenamento privado |
| `upload --dir <path> [flags]` | Faz upload dos arquivos de um diretório como chunks |
| `upload --stdin --name <name>` | Faz upload de um fluxo lido do stdin como um único objeto |
| `download --ref <id> --out <path> [flags]` | Baixa um objeto armazenado (remontado e verificado quanto à integridade) |
| `download --ref <id> --stdout` | Escreve um objeto armazenado no stdout (payload no stdout, erros no stderr) |
| `verify --ref <id>` | Reconfere o sha256 de um objeto armazenado sem gravá-lo em disco (os dados ainda são transferidos) |
| `delete --ref <id>[,<id>...]` | Apaga um ou mais itens armazenados (também as partes de um objeto dividido) |
| `list-remote` (alias `list-backups`) | Lista os itens armazenados |
| `meta --ref <id>` | Mostra os metadados armazenados de um item sem baixá-lo |
| `usage` | Informa quantos objetos e bytes estão armazenados |
| `version` (aliases `--version`, `-v`) | Imprime a versão e o commit do build |
| `logout` | Encerra a sessão no Telegram e a apaga localmente |

## Configuração (ambiente)

| Variável | Padrão | Significado |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Diretório de estado (sessão, config de destino, logs) |
| `MTPROTO_STORE_TAG` | `MTPS` | Sufixo que marca os canais de armazenamento desta ferramenta |
| `MTPROTO_STORE_LABEL` | (nenhum) | Nome opcional salvo como `label` nos metadados de cada item enviado (retornado por `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Seu próprio `api_id` de my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Seu próprio `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Máximo de MiB por parte, um arquivo maior é dividido em partes mais um manifesto |
| `MTPROTO_STORE_THREADS` | `4` | Threads de transferência paralelas |
| `MTPROTO_STORE_PART_KB` | `512` | Tamanho da parte de transferência, em KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (nenhum) | Senha [age](https://age-encryption.org) opcional (simétrica: criptografa e descriptografa) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (nenhum) | Lê a senha do age de um arquivo em vez do ambiente (mantém a senha fora de `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (nenhum) | Chave(s) pública(s) X25519 do age para criptografar (assimétrica) |
| `MTPROTO_STORE_AGE_IDENTITY` | (nenhum) | Chave secreta X25519 do age, ou um caminho para ela, para descriptografar |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (nenhum) | Defina como `1` para recusar armazenar ou restaurar qualquer coisa sem criptografia |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Timeout de uma transferência ou listagem, em segundos |

**Nota sobre criptografia:** os canais do Telegram não são criptografados ponta a ponta. Defina `MTPROTO_STORE_AGE_PASSPHRASE` (ou `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, ou um destinatário) para armazenar texto cifrado, de modo que o payload fique então privado em relação ao servidor, embora os metadados da legenda (nome, tamanhos, rótulo, id da operação e hora do upload) não fiquem. O age é um formato autenticado, portanto uma chave errada ou qualquer adulteração faz a descriptografia falhar em vez de gerar bytes inválidos, e nenhum hash separado do texto original é armazenado. Guarde a senha ou a chave com segurança: sem ela, os objetos criptografados não podem ser recuperados.

**Nota sobre os Termos de Serviço:** os padrões embutidos emulam o cliente oficial Telegram Desktop. Para suas próprias implantações, obtenha e defina seu próprio `api_id` / `api_hash` em <https://my.telegram.org> e revise os Termos de Serviço do Telegram. Você é responsável pelo modo como usa sua conta.

### Sessões e estado

O diretório de estado guarda tudo o que a ferramenta mantém entre execuções, sob `$MTPROTO_STORE_STATE`:

| Caminho | Conteúdo |
|---|---|
| `creds/telegram.session` | a **sessão** autenticada |
| `dests/telegram.json` | a referência do canal de armazenamento, mais o id, o nome e o número de telefone da conta |
| `staging/tg_auth.json` | estado de login de curta duração (entre `send-code` e `sign-in`) |
| `staging/*.mtps` | arquivos temporários de upload, removidos quando o upload termina |
| `logs/progress-*.json` | progresso por operação |

A **sessão é uma credencial sensível**: qualquer um que consiga lê-la controla a conta, sem prompt de senha ou 2FA. A ferramenta cria o diretório como `0700` (um que já exista mantém suas permissões) e grava a sessão como `0600`, mas a proteção real é *onde* você aponta `MTPROTO_STORE_STATE`. Mantenha-a em armazenamento privado. No Android especificamente, prefira o armazenamento **Credential-Encrypted** (por exemplo, sob `/data/misc_ce/<user>`), que só é desbloqueado depois que o usuário se autentica, ao armazenamento **Device-Encrypted** (por exemplo, `/data/adb`, legível antes do primeiro desbloqueio).

## Créditos

O núcleo desta ferramenta foi originalmente escrito por **Ash ([@ash-iir](https://github.com/ash-iir))**, que projetou o cliente de armazenamento MTProto compilado sobre o qual ela é construída. Todo o crédito pelo trabalho original vai para o seu autor. Este repositório extrai, remove a marca e generaliza esse trabalho em uma ferramenta autônoma e reutilizável.

## Agentes de IA

Este projeto acolhe contribuidores de IA e agentes. A ferramenta é headless e automatizável: todo comando responde em JSON (`"ok": true | false`), especificado em [CONTRACT.md](CONTRACT.md) e explicado para automação em [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Mudanças feitas por agentes são submetidas ao mesmo padrão de revisão das feitas por humanos, veja [CONTRIBUTING.md](CONTRIBUTING.md).

## Documentação

A documentação completa fica na [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), uma página por idioma. O contrato de comandos legível por máquina está em [CONTRACT.md](CONTRACT.md), o histórico de versões em [CHANGELOG.md](CHANGELOG.md), e a orientação de reporte em [SECURITY.md](SECURITY.md). Todas as páginas da wiki, exceto o contrato de comandos, são traduzidas, escolha seu idioma no topo da página.

## Veja também

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): um arquivo navegável e atualizado automaticamente de dados reais de `build.prop` de Pixel.

## Contatos

- https://victorgabriel.dev
- **Projeto:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Licença

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) e contribuidores. Veja [LICENSE](LICENSE). Rodar uma versão modificada como serviço de rede obriga você a oferecer o código-fonte dela.

## Marcas registradas

Telegram é uma marca registrada da Telegram FZ-LLC. MTProto é um protocolo desenvolvido pelo Telegram. Este projeto é independente e não é afiliado, endossado ou patrocinado pelo Telegram. Todos os outros nomes e marcas registradas são propriedade de seus respectivos donos.

## Etiquetas

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
