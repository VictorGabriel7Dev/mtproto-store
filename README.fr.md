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

*Utilisez Telegram comme stockage d'objets illimité et découpé en chunks sur le protocole natif MTProto, sous la forme d'un unique binaire CLI autonome.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | Français | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Pas de Python, pas d'API bot, pas de runtime externe. Un unique binaire Go statique qui se connecte à un compte utilisateur Telegram via MTProto et stocke des fichiers arbitraires sous forme de téléversements en chunks dans un canal privé.

## Ce qu'il fait

- Se connecte à un **compte utilisateur** Telegram (numéro de téléphone -> code de connexion -> mot de passe 2FA optionnel), en émulant le client officiel Telegram Desktop, ce qui garde les sessions stables et évite les conflits de déconnexion avec d'autres clients.
- Stocke des fichiers arbitraires sous forme de **téléversements en chunks** dans un canal privé, en contournant les limites de taille des bots. Chaque document stocké contient jusqu'à 1999 MiB, et les fichiers plus volumineux sont découpés automatiquement.
- Crée ou réutilise son propre **canal de stockage** privé, marqué d'un suffixe configurable, et ne choisit que des canaux créés par votre compte (ou celui que vous fixez avec `--channel-id`).
- Découpe les fichiers **de toute taille** sur plusieurs documents liés par un manifeste, de sorte que le plafond par fichier ne limite jamais un objet unique, et les parties sont réassemblées et vérifiées en intégrité au téléchargement.
- Vérifie l'intégrité avec un **sha256** stocké, contrôlé automatiquement au téléchargement, et une commande `verify` revérifie un objet stocké sans l'écrire sur le disque.
- **Chiffrement côté client** optionnel avec [age](https://age-encryption.org) (opt-in, désactivé par défaut), gardant les payloads privés vis-à-vis du serveur.
- Transmet un objet en **flux continu** directement depuis stdin (`upload --stdin`) ou vers stdout (`download --stdout`), afin qu'un producteur ou un consommateur puisse faire passer des données arbitrairement volumineuses par `tar` sans stocker au préalable l'objet entier sur le disque (un téléversement conserve une partie à la fois dans le répertoire d'état).
- Liste les éléments stockés, résiste à la limitation FLOOD_WAIT et imprime du JSON lisible par machine sur stdout (code de sortie non nul en cas d'erreur) pour faciliter le scripting.

Construit sur [`gotd/td`](https://github.com/gotd/td) (MTProto pur en Go).

## Installation

Téléchargez un binaire précompilé pour votre plateforme depuis la [dernière release](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest), pour Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) et Windows (amd64, arm64), chaque release incluant aussi `SHA256SUMS.txt`. Les binaires Linux statiques fonctionnent également sur Android. Ou compilez depuis le code source (ci-dessous).

## Compilation

Nécessite Go 1.26 ou version ultérieure.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` supprime les symboles de débogage et les tables DWARF (d'environ 23 Mo à 16 Mo). Il compile de façon croisée et statique pour n'importe quelle cible (sans CGO), et les mêmes binaires Linux statiques fonctionnent sur Android (arm64-v8a, armeabi-v7a, x86_64, x86) :

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Taille du binaire

| Build | Taille (une arch) |
|---|---|
| par défaut (`go build`) | ~23 Mo |
| `-s -w -trimpath` | ~16 Mo |
| ce qui précède, puis `upx --best --lzma` | ~5-6 Mo |

La pile MTProto (`gotd/td` plus un résolveur de camouflage TLS qui imite Telegram Desktop) constitue l'essentiel de la taille. La CI compresse les binaires de release Linux avec **UPX**, qui s'auto-extrait au démarrage avec une surcharge négligeable. Les binaires macOS et Windows sont publiés non compressés. Si vous préférez ne pas distribuer des binaires empaquetés, le build `-s -w` non compressé est la solution de repli.

## Utilisation

Chaque commande imprime un unique objet JSON sur stdout (`"ok": true | false`), sauf `download --stdout`, qui écrit l'objet lui-même.

| Commande | Objet |
|---|---|
| `send-code --phone <number>` | Démarre la connexion, Telegram envoie le code de connexion |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Termine la connexion |
| `bot-login --token <token>` | Se connecter en tant que bot (limité) |
| `check-auth` (alias `status`) | Rapporte l'état d'authentification |
| `init-storage [--title <title>] [--channel-id <id>]` | Crée ou réutilise le canal de stockage privé |
| `upload --dir <path> [flags]` | Téléverse les fichiers d'un répertoire sous forme de chunks |
| `upload --stdin --name <name>` | Téléverse un flux lu depuis stdin comme un seul objet |
| `download --ref <id> --out <path> [flags]` | Télécharge un objet stocké (réassemblé et vérifié en intégrité) |
| `download --ref <id> --stdout` | Écrit un objet stocké sur stdout (payload sur stdout, erreurs sur stderr) |
| `verify --ref <id>` | Revérifie le sha256 d'un objet stocké sans l'écrire sur le disque (les données sont tout de même transférées) |
| `delete --ref <id>[,<id>...]` | Supprime un ou plusieurs éléments stockés (aussi les parties d'un objet découpé) |
| `list-remote` (alias `list-backups`) | Liste les éléments stockés |
| `meta --ref <id>` | Affiche les métadonnées stockées d'un élément sans le télécharger |
| `usage` | Rapporte combien d'objets et d'octets sont stockés |
| `version` (aliases `--version`, `-v`) | Affiche la version et le commit du build |
| `logout` | Met fin à la session sur Telegram et la supprime localement |

## Configuration (environnement)

| Variable | Par défaut | Signification |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Répertoire d'état (session, config de destination, logs) |
| `MTPROTO_STORE_TAG` | `MTPS` | Suffixe qui marque les canaux de stockage de cet outil |
| `MTPROTO_STORE_LABEL` | (aucun) | Nom optionnel enregistré comme `label` dans les métadonnées de chaque élément téléversé (renvoyé par `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | Votre propre `api_id` depuis my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | Votre propre `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | MiB maximum par partie, un fichier plus grand est découpé en parties plus un manifeste |
| `MTPROTO_STORE_THREADS` | `4` | Threads de transfert parallèles |
| `MTPROTO_STORE_PART_KB` | `512` | Taille de la partie de transfert, en KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (aucun) | Phrase secrète [age](https://age-encryption.org) optionnelle (symétrique : chiffre et déchiffre) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (aucun) | Lit la phrase secrète age depuis un fichier au lieu de l'environnement (la garde hors de `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (aucun) | Clé(s) publique(s) X25519 age vers laquelle chiffrer (asymétrique) |
| `MTPROTO_STORE_AGE_IDENTITY` | (aucun) | Clé secrète X25519 age, ou un chemin vers elle, pour déchiffrer |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (aucun) | Mettre à `1` pour refuser de stocker ou de restaurer quoi que ce soit de non chiffré |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Délai d'expiration d'un transfert ou d'un listage, en secondes |

**Note sur le chiffrement :** les canaux Telegram ne sont pas chiffrés de bout en bout. Définissez `MTPROTO_STORE_AGE_PASSPHRASE` (ou `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, ou un destinataire) pour stocker du texte chiffré, de sorte que le payload soit alors privé vis-à-vis du serveur, même si les métadonnées de la légende (nom, tailles, libellé, id de l'opération et heure de téléversement) ne le sont pas. age est un format authentifié, donc une mauvaise clé ou toute altération fait échouer le déchiffrement au lieu de produire des octets erronés, et aucune empreinte distincte du texte en clair n'est stockée. Gardez la phrase secrète ou la clé en sécurité, sans elle les objets chiffrés ne peuvent pas être récupérés.

**Note sur les Conditions de Service :** les valeurs par défaut intégrées émulent le client officiel Telegram Desktop. Pour vos propres déploiements, obtenez et définissez vos propres `api_id` / `api_hash` sur <https://my.telegram.org> et consultez les Conditions de Service de Telegram. Vous êtes responsable de la façon dont vous utilisez votre compte.

### Sessions et état

Le répertoire d'état contient tout ce que l'outil conserve entre les exécutions, sous `$MTPROTO_STORE_STATE` :

| Chemin | Contenu |
|---|---|
| `creds/telegram.session` | la **session** authentifiée |
| `dests/telegram.json` | la référence du canal de stockage, ainsi que l'id, le nom et le numéro de téléphone du compte |
| `staging/tg_auth.json` | état de connexion de courte durée (entre `send-code` et `sign-in`) |
| `staging/*.mtps` | fichiers de téléversement temporaires, supprimés à la fin du téléversement |
| `logs/progress-*.json` | progression par opération |

La **session est une information d'identification sensible** : quiconque peut la lire contrôle le compte, sans invite de mot de passe ni de 2FA. L'outil crée le répertoire en `0700` (un répertoire déjà existant conserve ses permissions) et écrit la session en `0600`, mais la vraie protection est *l'endroit* où vous pointez `MTPROTO_STORE_STATE`. Gardez-la sur un stockage privé. Sur Android en particulier, préférez le stockage **Credential-Encrypted** (par exemple sous `/data/misc_ce/<user>`), qui n'est déverrouillé qu'après l'authentification de l'utilisateur, au stockage **Device-Encrypted** (par exemple `/data/adb`, lisible avant le premier déverrouillage).

## Crédits

Le cœur de cet outil a été écrit à l'origine par **Ash ([@ash-iir](https://github.com/ash-iir))**, qui a conçu le client de stockage MTProto compilé sur lequel il repose. Tout le crédit du travail original revient à son auteur. Ce dépôt extrait, démarque et généralise ce travail en un outil autonome et réutilisable.

## Agents IA

Ce projet accueille les contributeurs IA et les agents. L'outil est headless et scriptable : chaque commande répond en JSON (`"ok": true | false`), spécifié dans [CONTRACT.md](CONTRACT.md) et expliqué pour l'automatisation dans [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Les changements rédigés par des agents sont tenus au même niveau de revue que ceux des humains, voir [CONTRIBUTING.md](CONTRIBUTING.md).

## Documentation

La documentation complète se trouve dans le [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), une page par langue. Le contrat de commandes lisible par machine est dans [CONTRACT.md](CONTRACT.md), l'historique des versions dans [CHANGELOG.md](CHANGELOG.md), et les consignes de signalement dans [SECURITY.md](SECURITY.md). Toutes les pages du wiki, sauf le contrat de commandes, sont traduites, choisissez votre langue en haut de la page.

## Voir aussi

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop) : une archive navigable et mise à jour automatiquement de vraies données `build.prop` de Pixel.

## Contacts

- https://victorgabriel.dev
- **Projet :** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub :** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram :** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord :** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn :** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram :** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp :** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail :** contato@victorgabriel.dev

## Licence

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) et contributeurs. Voir [LICENSE](LICENSE). Exécuter une version modifiée comme service réseau vous oblige à en offrir le code source.

## Marques déposées

Telegram est une marque déposée de Telegram FZ-LLC. MTProto est un protocole développé par Telegram. Ce projet est indépendant et n'est ni affilié à Telegram, ni approuvé ou sponsorisé par lui. Tous les autres noms et marques déposées sont la propriété de leurs détenteurs respectifs.

## Étiquettes

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
