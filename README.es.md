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

*Usa Telegram como almacenamiento de objetos ilimitado y en chunks sobre el protocolo nativo MTProto, en forma de un único binario de CLI autocontenido.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | Español | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Sin Python, sin bot API, sin runtime externo. Un único binario Go estático que inicia sesión en una cuenta de usuario de Telegram sobre MTProto y almacena archivos arbitrarios como subidas en chunks en un canal privado.

## Qué hace

- Inicia sesión en una **cuenta de usuario** de Telegram (número de teléfono -> código de inicio de sesión -> contraseña 2FA opcional), emulando el cliente oficial Telegram Desktop, lo que mantiene las sesiones estables y evita conflictos de cierre de sesión con otros clientes.
- Almacena archivos arbitrarios como **subidas en chunks** en un canal privado, sorteando los límites de tamaño de los bots. Cada documento almacenado admite hasta 1999 MiB, y los archivos más grandes se dividen automáticamente.
- Crea o reutiliza su propio **canal de almacenamiento** privado, marcado con un sufijo configurable, y elige únicamente canales creados por tu cuenta (o el que fijes con `--channel-id`).
- Divide archivos **de cualquier tamaño** en varios documentos ligados por un manifiesto, de modo que el tope por archivo nunca limite un único objeto, y las partes se reensamblan y se verifica su integridad en la descarga.
- Verifica la integridad con un **sha256** almacenado, comprobado automáticamente en la descarga, y un comando `verify` vuelve a comprobar un objeto almacenado sin escribirlo en disco.
- **Cifrado del lado del cliente** opcional con [age](https://age-encryption.org) (opcional, desactivado por defecto), manteniendo los payloads privados frente al servidor.
- Transmite en **streaming** un objeto directamente desde stdin (`upload --stdin`) o hacia stdout (`download --stdout`), de modo que un productor o consumidor pueda canalizar datos arbitrariamente grandes por `tar` sin guardar antes el objeto completo en disco (una subida mantiene una parte a la vez en el directorio de estado).
- Lista los elementos almacenados, resiste la limitación de FLOOD_WAIT e imprime JSON legible por máquina en stdout (salida distinta de cero en caso de error) para facilitar la automatización.

Construido sobre [`gotd/td`](https://github.com/gotd/td) (MTProto puro en Go).

## Instalación

Descarga un binario precompilado para tu plataforma desde el [último release](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), para Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) y Windows (amd64, arm64), y cada release también incluye `SHA256SUMS.txt`. Los binarios Linux estáticos también funcionan en Android. O compila desde el código fuente (abajo).

## Compilación

Requiere Go 1.26 o posterior.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` elimina los símbolos de depuración y las tablas DWARF (de unos 23 MB a 16 MB). Compila de forma cruzada y estática para cualquier destino (sin CGO), y los mismos binarios Linux estáticos funcionan en Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Tamaño del binario

| Build | Tamaño (una arch) |
|---|---|
| por defecto (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| lo anterior, luego `upx --best --lzma` | ~5-6 MB |

La stack MTProto (`gotd/td` más un resolvedor de camuflaje TLS que imita a Telegram Desktop) es el grueso del tamaño. El CI comprime los binarios de release para Linux con **UPX**, que se autoextrae al arrancar con una sobrecarga insignificante. Los binarios para macOS y Windows se publican sin comprimir. Si prefieres no distribuir binarios empaquetados, el build `-s -w` sin comprimir es la alternativa.

## Uso

Cada comando imprime un único objeto JSON en stdout (`"ok": true | false`), excepto `download --stdout`, que escribe el propio objeto.

| Comando | Propósito |
|---|---|
| `send-code --phone <number>` | Inicia el login, Telegram envía el código de inicio de sesión |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Completa el login |
| `bot-login --token <token>` | Inicia sesión como bot (limitado) |
| `check-auth` (alias `status`) | Informa el estado de autenticación |
| `init-storage [--title <title>] [--channel-id <id>]` | Crea o reutiliza el canal de almacenamiento privado |
| `upload --dir <path> [flags]` | Sube los archivos de un directorio como chunks |
| `upload --stdin --name <name>` | Sube un flujo leído desde stdin como un único objeto |
| `download --ref <id> --out <path> [flags]` | Descarga un objeto almacenado (reensamblado y verificado en integridad) |
| `download --ref <id> --stdout` | Escribe un objeto almacenado en stdout (payload en stdout, errores en stderr) |
| `verify --ref <id>` | Vuelve a comprobar el sha256 de un objeto almacenado sin escribirlo en disco (los datos se transfieren igualmente) |
| `delete --ref <id>[,<id>...]` | Elimina uno o más elementos almacenados (también las partes de un objeto dividido) |
| `list-remote` (alias `list-backups`) | Lista los elementos almacenados |
| `meta --ref <id>` | Muestra los metadatos almacenados de un elemento sin descargarlo |
| `usage` | Informa cuántos objetos y bytes están almacenados |
| `version` (aliases `--version`, `-v`) | Imprime la versión y el commit de la compilación |
| `logout` | Cierra la sesión en Telegram y la elimina localmente |

## Configuración (entorno)

| Variable | Por defecto | Significado |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Directorio de estado (sesión, config de destino, logs) |
| `MTPROTO_STORE_TAG` | `MTPS` | Sufijo que marca los canales de almacenamiento de esta herramienta |
| `MTPROTO_STORE_LABEL` | (ninguno) | Nombre opcional guardado como `label` en los metadatos de cada elemento subido (devuelto por `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Tu propio `api_id` de my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Tu propio `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Máximo de MiB por parte, un archivo mayor se divide en partes más un manifiesto |
| `MTPROTO_STORE_THREADS` | `4` | Hilos de transferencia paralelos |
| `MTPROTO_STORE_PART_KB` | `512` | Tamaño de la parte de transferencia, en KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (ninguno) | Contraseña [age](https://age-encryption.org) opcional (simétrica: cifra y descifra) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (ninguno) | Lee la contraseña de age desde un archivo en vez del entorno (la mantiene fuera de `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (ninguno) | Clave(s) pública(s) X25519 de age para cifrar (asimétrica) |
| `MTPROTO_STORE_AGE_IDENTITY` | (ninguno) | Clave secreta X25519 de age, o una ruta a ella, para descifrar |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (ninguno) | Ponlo en `1` para que se niegue a almacenar o restaurar cualquier cosa sin cifrar |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Timeout de una transferencia o un listado, en segundos |

**Nota sobre el cifrado:** los canales de Telegram no están cifrados de extremo a extremo. Define `MTPROTO_STORE_AGE_PASSPHRASE` (o `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, o un destinatario) para almacenar texto cifrado, de modo que el payload quede entonces privado frente al servidor, aunque los metadatos de la leyenda (nombre, tamaños, etiqueta, id de la operación y hora de subida) no lo estén. age es un formato autenticado, así que una clave incorrecta o cualquier manipulación hace fallar el descifrado en lugar de producir bytes incorrectos, y no se almacena ningún hash aparte del texto original. Guarda la contraseña o la clave de forma segura: sin ella, los objetos cifrados no pueden recuperarse.

**Nota sobre los Términos de Servicio:** los valores por defecto integrados emulan el cliente oficial Telegram Desktop. Para tus propios despliegues, obtén y configura tu propio `api_id` / `api_hash` en <https://my.telegram.org> y revisa los Términos de Servicio de Telegram. Eres responsable de cómo usas tu cuenta.

### Sesiones y estado

El directorio de estado guarda todo lo que la herramienta mantiene entre ejecuciones, bajo `$MTPROTO_STORE_STATE`:

| Ruta | Contenido |
|---|---|
| `creds/telegram.session` | la **sesión** autenticada |
| `dests/telegram.json` | la referencia del canal de almacenamiento, además del id, el nombre y el número de teléfono de la cuenta |
| `staging/tg_auth.json` | estado de login de corta duración (entre `send-code` y `sign-in`) |
| `staging/*.mtps` | archivos temporales de subida, eliminados cuando la subida termina |
| `logs/progress-*.json` | progreso por operación |

La **sesión es una credencial sensible**: cualquiera que pueda leerla controla la cuenta, sin solicitar contraseña ni 2FA. La herramienta crea el directorio como `0700` (uno que ya exista conserva sus permisos) y escribe la sesión como `0600`, pero la protección real es *dónde* apuntas `MTPROTO_STORE_STATE`. Mantenla en almacenamiento privado. En Android en concreto, prefiere el almacenamiento **Credential-Encrypted** (por ejemplo, bajo `/data/misc_ce/<user>`), que solo se desbloquea después de que el usuario se autentica, frente al almacenamiento **Device-Encrypted** (por ejemplo, `/data/adb`, legible antes del primer desbloqueo).

## Créditos

El núcleo de esta herramienta fue originalmente escrito por **Ash ([@ash-iir](https://github.com/ash-iir))**, quien diseñó el cliente de almacenamiento MTProto compilado sobre el que está construida. Todo el crédito del trabajo original va para su autor. Este repositorio extrae, quita la marca y generaliza ese trabajo en una herramienta autónoma y reutilizable.

## Agentes de IA

Este proyecto acoge a contribuidores de IA y agentes. La herramienta es headless y automatizable: cada comando responde en JSON (`"ok": true | false`), especificado en [CONTRACT.md](CONTRACT.md) y explicado para la automatización en [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Los cambios hechos por agentes se someten al mismo estándar de revisión que los de humanos, consulta [CONTRIBUTING.md](CONTRIBUTING.md).

## Documentación

La documentación completa está en la [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), una página por idioma. El contrato de comandos legible por máquina está en [CONTRACT.md](CONTRACT.md), el historial de versiones en [CHANGELOG.md](CHANGELOG.md), y la orientación de reporte en [SECURITY.md](SECURITY.md). Todas las páginas de la wiki, excepto el contrato de comandos, están traducidas, elige tu idioma en la parte superior de la página.

## Véase también

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): un archivo navegable y actualizado automáticamente de datos reales de `build.prop` de Pixel.

## Contactos

- https://victorgabriel.dev
- **Proyecto:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Licencia

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) y contribuidores. Consulta [LICENSE](LICENSE). Ejecutar una versión modificada como servicio de red te obliga a ofrecer su código fuente.

## Marcas registradas

Telegram es una marca registrada de Telegram FZ-LLC. MTProto es un protocolo desarrollado por Telegram. Este proyecto es independiente y no está afiliado, respaldado ni patrocinado por Telegram. Todos los demás nombres y marcas registradas son propiedad de sus respectivos dueños.

## Etiquetas

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
