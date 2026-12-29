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

# Pour les agents IA

mtproto-store est conçu pour être piloté par des scripts et des agents, pas seulement par des humains. Cette page est le contrat rapide pour un appelant automatisé. La spécification complète et faisant autorité est [CONTRACT.md](../../CONTRACT.md).

## Le contrat en un paragraphe

Chaque commande imprime exactement un objet JSON sur stdout et rien d'autre. L'objet porte toujours un booléen `ok`. En cas de succès, `ok` vaut `true` et les champs spécifiques à la commande sont présents. En cas d'échec, `ok` vaut `false`, un code d'erreur `code` stable et un `message` humain sont définis, et le processus se termine avec un code non nul. Parsez stdout comme du JSON, branchez selon `ok`, et ne faites jamais de scraping du texte humain. La seule exception est `download --stdout` : cette commande écrit les octets de l'objet sur stdout, n'imprime aucun JSON en cas de succès et envoie l'objet d'erreur sur stderr.

## Le piloter en toute sécurité

- Lisez [CONTRACT.md](../../CONTRACT.md) pour les champs exacts et les codes d'erreur de chaque commande avant de l'appeler.
- Pointez `MTPROTO_STORE_STATE` vers un stockage privé : il contient la session, qui est une information d'identification de compte complète.
- Traitez `send-code` puis `sign-in` comme une connexion en deux étapes, l'état de courte durée vit sous le répertoire d'état entre les deux.
- Pour de grandes entrées, l'outil découpe un objet en parties plus un manifeste, de sorte qu'un appelant travaille avec l'unique handle renvoyé, pas avec les parties individuelles.
- Définissez `MTPROTO_STORE_AGE_PASSPHRASE` (ou un destinataire) pour stocker du texte chiffré, et gardez la clé, sans elle les données ne peuvent pas être récupérées.
- Attendez-vous à un backoff de FLOOD_WAIT lors de la limitation de Telegram, accordez aux opérations longues un timeout généreux (`MTPROTO_STORE_TIMEOUT_SEC`).
- Un `verify` terminé renvoie `ok: true` même lorsque l'objet est endommagé. Vérifiez aussi `verified`.

## Contribuer en tant qu'agent

Les changements rédigés par des agents sont bienvenus et tenus au même niveau de revue que ceux des humains. Suivez [CONTRIBUTING.md](../../CONTRIBUTING.md) : gardez le périmètre étroit, gardez le contrat JSON stable, exécutez `gofmt`, `go vet ./...`, `go test ./...` et `python3 scripts/check-sync.py`, et rédigez la pull request en anglais.
