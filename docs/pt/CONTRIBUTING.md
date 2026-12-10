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

# Contribuindo para o mtproto-store

Obrigado por ajudar a melhorar o mtproto-store. Contribuidores humanos e contribuidores de IA ou agentes são igualmente bem-vindos e mantidos no mesmo padrão de revisão (veja [agentes de IA](AI-AGENTS.md)).

## Regras básicas

- Abra uma issue (ou use um dos contatos abaixo) antes de uma mudança grande, para que a direção seja acordada primeiro.
- Mantenha o escopo restrito: uma correção ou funcionalidade por pull request.
- Siga as convenções da casa: Go idiomático (`gofmt`, `go vet` limpo), o contrato JSON headless em [CONTRACT.md](../../CONTRACT.md), comentários de código curtos, e o banner completo da cadeia de contatos em cada arquivo-fonte.
- As builds são sempre release, nunca debug.
- As traduções devem preservar os diacríticos (sem conversão para ASCII), e o `CHANGELOG.md` permanece somente em inglês.

## Enviando uma mudança

1. Faça o fork e crie um branch a partir do branch padrão (`main`).
2. Faça a mudança, depois rode as verificações disponíveis: `gofmt`, `go vet ./...`, `go test ./...` e `python3 scripts/check-sync.py`.
3. Descreva o que e o porquê no pull request. Mantenha as mensagens de commit em inglês.

## Relatando um problema

- Bugs: abra uma issue com a sua plataforma, a versão do binário e os passos para reproduzir.
- Problemas de segurança: NÃO abra uma issue pública, veja [SECURITY.md](SECURITY.md).

## Contatos

- https://victorgabriel.dev
- **Projeto:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
