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

# Contribuer à mtproto-store

Merci d'aider à améliorer mtproto-store. Les contributeurs humains et les contributeurs IA ou agents sont également les bienvenus et soumis au même niveau de revue (voir [agents IA](AI-AGENTS.md)).

## Règles de base

- Ouvrez une issue (ou utilisez un des contacts ci-dessous) avant un changement important, afin que la direction soit d'abord convenue.
- Gardez une portée restreinte : une correction ou fonctionnalité par pull request.
- Respectez les conventions du projet : du Go idiomatique (`gofmt`, `go vet` propre), le contrat JSON headless dans [CONTRACT.md](../../CONTRACT.md), des commentaires de code courts, et la bannière complète de la chaîne de contacts dans chaque fichier source.
- Les builds sont toujours en release, jamais en debug.
- Les traductions doivent préserver les signes diacritiques (pas de conversion en ASCII), et le `CHANGELOG.md` reste uniquement en anglais.

## Soumettre un changement

1. Forkez et créez une branche à partir de la branche par défaut (`main`).
2. Effectuez le changement, puis lancez les vérifications disponibles : `gofmt`, `go vet ./...`, `go test ./...` et `python3 scripts/check-sync.py`.
3. Décrivez quoi et pourquoi dans le pull request. Gardez les messages de commit en anglais.

## Signaler un problème

- Bogues : ouvrez une issue avec votre plateforme, la version du binaire et les étapes pour reproduire.
- Problèmes de sécurité : n'ouvrez PAS d'issue publique, voir [SECURITY.md](SECURITY.md).

## Contacts

- https://victorgabriel.dev
- **Projet :** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
