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

# Contribuir a mtproto-store

Gracias por ayudar a mejorar mtproto-store. Los contribuyentes humanos y los de IA o agentes son igualmente bienvenidos y se les exige el mismo nivel de revisión (consulta [agentes de IA](AI-AGENTS.md)).

## Reglas básicas

- Abre un issue (o contacta por una de las vías de abajo) antes de un cambio grande, para acordar primero la dirección.
- Mantén el alcance acotado: una corrección o función por pull request.
- Respeta las convenciones del proyecto: Go idiomático (`gofmt`, `go vet` limpio), el contrato JSON headless en [CONTRACT.md](../../CONTRACT.md), comentarios de código breves, y el banner completo de la cadena de contactos en cada archivo fuente.
- Las compilaciones son siempre release, nunca debug.
- Las traducciones deben conservar los diacríticos (sin conversión a ASCII), y el `CHANGELOG.md` permanece solo en inglés.

## Enviar un cambio

1. Haz un fork y crea una rama a partir de la rama por defecto (`main`).
2. Haz el cambio, luego ejecuta las comprobaciones disponibles: `gofmt`, `go vet ./...`, `go test ./...` y `python3 scripts/check-sync.py`.
3. Describe qué y por qué en el pull request. Mantén los mensajes de commit en inglés.

## Informar de un problema

- Errores: abre un issue con tu plataforma, la versión del binario y los pasos para reproducirlo.
- Problemas de seguridad: NO abras un issue público, consulta [SECURITY.md](SECURITY.md).

## Contactos

- https://victorgabriel.dev
- **Proyecto:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
