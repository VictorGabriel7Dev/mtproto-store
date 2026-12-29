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

# Política de Seguridad

## Versiones admitidas

Solo se admite la última versión publicada de mtproto-store. Por favor, reproduce el problema en la última versión antes de informar.

## Informar de una vulnerabilidad

Informa de forma privada por cualquiera de los contactos de abajo. Por favor, no abras un issue público para un problema de seguridad. Incluye la versión del binario, tu plataforma y los pasos para reproducirlo.

## Notas de gestión

- El archivo de sesión local es una credencial sensible: cualquiera que pueda leerlo controla la cuenta, sin que se pida contraseña ni 2FA. Trata una sesión filtrada como un compromiso total de la cuenta y ejecuta `logout` para cerrarla. Si la respuesta no es `"revoked": true`, Telegram no lo confirmó: cierra la sesión desde la lista de dispositivos de una aplicación de Telegram.
- Los canales de Telegram no están cifrados de extremo a extremo. El cifrado opcional de age protege el contenido frente al servidor, pero los metadatos de la leyenda (nombre, tamaños, etiqueta, id de la operación y hora de subida) no están cifrados. age es autenticado, así que manipular el texto cifrado almacenado hace fallar el descifrado en lugar de producir un texto incorrecto. No se guarda ningún hash del texto original en la leyenda.
- La integridad de un objeto **sin cifrar** se basa en el `sha256` registrado en su leyenda, que cualquiera que pueda publicar en el canal también podría escribir. Esto es adecuado para el modelo previsto (un canal privado que solo tú controlas). Si el canal se comparte, usa el cifrado de age con una contraseña y define `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, para que se rechace un objeto sin cifrar publicado por otra persona, y considera los nombres y tamaños de los objetos visibles para todos los miembros del canal.
- Una contraseña o identidad pasada mediante `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` puede leerse en el entorno del proceso (`/proc/<pid>/environ`) por quien pueda inspeccionarlo. En una máquina compartida, prefiere `MTPROTO_STORE_AGE_PASSPHRASE_FILE` o un archivo de identidad. Los argumentos del comando (`--code`, `--password`, `--token`) son igual de legibles mientras el comando se ejecuta.

## Contactos

- https://victorgabriel.dev
- **Proyecto:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
