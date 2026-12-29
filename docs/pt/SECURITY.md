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

# Política de Segurança

## Versões suportadas

Apenas a versão lançada mais recente do mtproto-store é suportada. Por favor, reproduza na versão mais recente antes de relatar.

## Relatando uma vulnerabilidade

Relate de forma privada por qualquer um dos contatos abaixo. Por favor, não abra uma issue pública para um problema de segurança. Inclua a versão do binário, a sua plataforma e os passos para reproduzir.

## Notas de tratamento

- O arquivo de sessão local é uma credencial sensível: qualquer pessoa que consiga lê-lo controla a conta, sem pedido de senha ou 2FA. Trate uma sessão vazada como um comprometimento total da conta e execute `logout` para encerrá-la. Se a resposta não for `"revoked": true`, o Telegram não confirmou: encerre a sessão pela lista de dispositivos de um aplicativo do Telegram.
- Os canais do Telegram não são criptografados de ponta a ponta. A criptografia opcional do age protege o conteúdo contra o servidor, mas os metadados da legenda (nome, tamanhos, rótulo, id da operação e hora do upload) não são criptografados. O age é autenticado, então adulterar o texto cifrado armazenado faz a descriptografia falhar em vez de gerar um texto incorreto. Nenhum hash do texto original é guardado na legenda.
- A integridade de um objeto **não criptografado** depende do `sha256` registrado na legenda, que qualquer pessoa com permissão de postar no canal também poderia escrever. Isso é adequado ao modelo previsto (um canal privado que só você controla). Se o canal for compartilhado, use a criptografia do age com uma senha e defina `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, para que um objeto não criptografado postado por outra pessoa seja recusado, e considere os nomes e tamanhos dos objetos visíveis a todos os membros do canal.
- Uma senha ou identidade passada por `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` pode ser lida no ambiente do processo (`/proc/<pid>/environ`) por quem conseguir inspecioná-lo. Em uma máquina compartilhada, prefira `MTPROTO_STORE_AGE_PASSPHRASE_FILE` ou um arquivo de identidade. Os argumentos de comando (`--code`, `--password`, `--token`) ficam igualmente legíveis enquanto o comando está em execução.

## Contatos

- https://victorgabriel.dev
- **Projeto:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
