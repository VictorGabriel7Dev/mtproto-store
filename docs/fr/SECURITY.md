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

# Politique de Sécurité

## Versions prises en charge

Seule la dernière version publiée de mtproto-store est prise en charge. Veuillez reproduire le problème sur la dernière release avant de le signaler.

## Signaler une vulnérabilité

Signalez-la en privé par l'un des contacts ci-dessous. Veuillez ne pas ouvrir d'issue publique pour un problème de sécurité. Indiquez la version du binaire, votre plateforme et les étapes pour reproduire.

## Notes de traitement

- Le fichier de session local est un identifiant sensible : quiconque peut le lire contrôle le compte, sans aucune demande de mot de passe ni de 2FA. Considérez une session divulguée comme une compromission totale du compte et exécutez `logout` pour y mettre fin. Si la réponse n'est pas `"revoked": true`, Telegram ne l'a pas confirmé : mettez fin à la session depuis la liste des appareils d'une application Telegram.
- Les canaux Telegram ne sont pas chiffrés de bout en bout. Le chiffrement optionnel par age protège le contenu vis-à-vis du serveur, mais les métadonnées de la légende (nom, tailles, libellé, id de l'opération et heure de téléversement) ne sont pas chiffrées. age est authentifié, donc altérer le texte chiffré stocké fait échouer le déchiffrement au lieu de produire un texte erroné. Aucune empreinte du texte en clair n'est stockée dans la légende.
- L'intégrité d'un objet **non chiffré** repose sur le `sha256` inscrit dans sa légende, que toute personne pouvant publier dans le canal pourrait aussi écrire. Cela convient au modèle prévu (un canal privé que vous seul contrôlez). Si un canal est partagé, utilisez le chiffrement age avec une phrase secrète et définissez `MTPROTO_STORE_REQUIRE_ENCRYPTION=1`, afin qu'un objet non chiffré publié par quelqu'un d'autre soit refusé, et considérez les noms et tailles des objets comme visibles par tous les membres du canal.
- Une phrase secrète ou une identité transmise via `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` est lisible dans l'environnement du processus (`/proc/<pid>/environ`) par quiconque peut l'inspecter. Sur une machine partagée, préférez `MTPROTO_STORE_AGE_PASSPHRASE_FILE` ou un fichier d'identité. Les arguments de commande (`--code`, `--password`, `--token`) sont tout aussi lisibles pendant l'exécution de la commande.

## Contacts

- https://victorgabriel.dev
- **Projet :** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
