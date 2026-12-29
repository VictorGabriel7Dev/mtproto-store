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

mtproto-store está hecho para ser conducido por scripts y agentes, no solo por humanos. Esta página es el contrato rápido para un llamador automatizado. La especificación completa y autoritativa es [CONTRACT.md](../../CONTRACT.md).

## El contrato en un párrafo

Cada comando imprime exactamente un objeto JSON en stdout y nada más. El objeto siempre lleva un booleano `ok`. En caso de éxito, `ok` es `true` y los campos específicos del comando están presentes. En caso de fallo, `ok` es `false`, se definen un código de error `code` estable y un `message` humano, y el proceso sale con un código distinto de cero. Parsea stdout como JSON, ramifica según `ok`, y nunca hagas scraping de texto humano. La única excepción es `download --stdout`: escribe los bytes del objeto en stdout, no imprime JSON si tiene éxito y envía el objeto de error a stderr.

## Conducirlo con seguridad

- Lee [CONTRACT.md](../../CONTRACT.md) para los campos exactos y los códigos de error de cada comando antes de llamarlo.
- Apunta `MTPROTO_STORE_STATE` a un almacenamiento privado: contiene la sesión, que es una credencial de cuenta completa.
- Trata `send-code` y luego `sign-in` como un login en dos pasos, el estado de corta duración vive bajo el directorio de estado entre ambos.
- Para entradas grandes, la herramienta divide un objeto en partes más un manifiesto, así que un llamador trabaja con el único handle devuelto, no con las partes individuales.
- Define `MTPROTO_STORE_AGE_PASSPHRASE` (o un destinatario) para almacenar texto cifrado, y guarda la clave, sin ella los datos no pueden recuperarse.
- Espera backoff de FLOOD_WAIT en la limitación de Telegram, dale a las operaciones largas un timeout generoso (`MTPROTO_STORE_TIMEOUT_SEC`).
- Un `verify` que termina devuelve `ok: true` aunque el objeto esté dañado. Comprueba también `verified`.

## Contribuir como agente

Los cambios escritos por agentes son bienvenidos y se someten al mismo estándar de revisión que los de humanos. Sigue [CONTRIBUTING.md](../../CONTRIBUTING.md): mantén el alcance estrecho, mantén el contrato JSON estable, ejecuta `gofmt`, `go vet ./...`, `go test ./...` y `python3 scripts/check-sync.py`, y escribe el pull request en inglés.
