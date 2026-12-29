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

# Para agentes de IA

O mtproto-store foi feito para ser conduzido por scripts e agentes, não apenas por humanos. Esta página é o contrato rápido para um chamador automatizado. A especificação completa e definitiva é o [CONTRACT.md](../../CONTRACT.md).

## O contrato em um parágrafo

Todo comando imprime exatamente um objeto JSON no stdout e nada mais. O objeto sempre carrega um booleano `ok`. Em caso de sucesso, `ok` é `true` e os campos específicos do comando estão presentes. Em caso de falha, `ok` é `false`, um código de erro `code` estável e uma `message` humana são definidos, e o processo sai com código diferente de zero. Faça o parse do stdout como JSON, ramifique com base em `ok` e nunca faça scraping de texto humano. A única exceção é `download --stdout`: ele escreve os bytes do objeto no stdout, não imprime JSON em caso de sucesso e envia o objeto de erro para o stderr.

## Conduzindo com segurança

- Leia o [CONTRACT.md](../../CONTRACT.md) para os campos exatos e os códigos de erro de cada comando antes de chamá-lo.
- Aponte `MTPROTO_STORE_STATE` para um armazenamento privado: ele guarda a sessão, que é uma credencial de conta completa.
- Trate `send-code` e depois `sign-in` como um login em dois passos, o estado de curta duração vive sob o diretório de estado entre eles.
- Para entradas grandes, a ferramenta divide um objeto em partes mais um manifesto, então um chamador trabalha com o único handle retornado, não com as partes individuais.
- Defina `MTPROTO_STORE_AGE_PASSPHRASE` (ou um destinatário) para armazenar texto cifrado, e guarde a chave, sem ela os dados não podem ser recuperados.
- Espere backoff de FLOOD_WAIT no throttling do Telegram, dê às operações longas um timeout generoso (`MTPROTO_STORE_TIMEOUT_SEC`).
- Um `verify` concluído retorna `ok: true` mesmo quando o objeto está danificado. Confira também `verified`.

## Contribuindo como agente

Mudanças escritas por agentes são bem-vindas e submetidas ao mesmo padrão de revisão das feitas por humanos. Siga o [CONTRIBUTING.md](../../CONTRIBUTING.md): mantenha o escopo estreito, mantenha o contrato JSON estável, rode `gofmt`, `go vet ./...`, `go test ./...` e `python3 scripts/check-sync.py`, e escreva o pull request em inglês.
