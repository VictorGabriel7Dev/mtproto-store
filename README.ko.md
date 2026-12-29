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

*네이티브 MTProto 프로토콜을 통해 Telegram 을 무제한의 청크 분할 오브젝트 스토리지로 활용하세요, 단일의 자기 완결형 CLI 바이너리로.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | 한국어 | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Python 도, bot API 도, 외부 런타임도 필요 없습니다. MTProto 를 통해 Telegram 사용자 계정에 로그인하고, 임의의 파일을 비공개 채널에 청크 분할 업로드로 저장하는 단일 정적 Go 바이너리입니다.

## 기능

- Telegram **사용자 계정**에 로그인합니다(전화번호 -> 로그인 코드 -> 선택적 2FA 비밀번호). 공식 Telegram Desktop 클라이언트를 에뮬레이트하므로 세션이 안정적으로 유지되고 다른 클라이언트와의 로그아웃 충돌을 피할 수 있습니다.
- 임의의 파일을 비공개 채널에 **청크 분할 업로드**로 저장하여 bot 의 크기 제한을 우회합니다. 저장되는 문서 하나의 최대 크기는 1999 MiB 이며, 이보다 큰 파일은 자동으로 분할됩니다.
- 설정 가능한 접미사로 태그가 붙은 자체 비공개 **스토리지 채널**을 생성하거나 재사용하며, 사용자의 계정이 만든 채널(또는 `--channel-id` 로 고정한 채널)만 선택합니다.
- **어떤 크기의** 파일이든 매니페스트로 묶인 여러 문서에 걸쳐 분할하므로, 파일당 상한이 단일 오브젝트를 제한하는 일이 없습니다. 파트는 다운로드 시 재조립되고 무결성이 검사됩니다.
- 저장된 **sha256** 으로 무결성을 검증합니다(다운로드 시 자동으로 확인되며, `verify` 명령은 디스크에 쓰지 않고 저장된 오브젝트를 다시 확인합니다).
- [age](https://age-encryption.org) 를 이용한 선택적 **클라이언트 측 암호화**(옵트인, 기본값은 비활성)로, 페이로드를 서버로부터 비공개로 유지합니다.
- 오브젝트를 stdin 에서 바로 **스트리밍**으로 받거나(`upload --stdin`) stdout 으로 내보내므로(`download --stdout`), 생산자나 소비자가 오브젝트 전체를 디스크에 임시 저장하지 않고도 임의 크기의 데이터를 `tar` 로 파이프할 수 있습니다(업로드할 때는 상태 디렉터리에 파트를 한 번에 하나씩만 보관합니다).
- 저장된 항목을 나열하며, FLOOD_WAIT 스로틀링을 견디고, 스크립트 작성이 쉽도록 기계가 읽을 수 있는 JSON 을 stdout 에 출력합니다(오류 시 0 이 아닌 종료 코드).

[`gotd/td`](https://github.com/gotd/td)(순수 Go 로 구현된 MTProto)를 기반으로 합니다.

## 설치

사용 중인 플랫폼에 맞는 사전 빌드된 바이너리를 [최신 릴리스](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest)에서 다운로드하세요, Linux(arm64, armv7, amd64, 386), macOS(amd64, arm64), Windows(amd64, arm64) 를 지원하며, 각 릴리스에는 `SHA256SUMS.txt` 도 함께 제공됩니다. 정적 Linux 바이너리는 Android 에서도 실행됩니다. 또는 소스에서 빌드하세요(아래 참조).

## 빌드

Go 1.26 이상이 필요합니다.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` 은 디버그 심볼과 DWARF 테이블을 제거합니다(약 23 MB -> 16 MB). CGO 없이 모든 타깃에 대해 정적으로 크로스 컴파일되며, 동일한 정적 Linux 바이너리가 Android 에서도 실행됩니다(arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### 바이너리 크기

| 빌드 | 크기(단일 아키텍처) |
|---|---|
| 기본값(`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| 위 빌드에 이어 `upx --best --lzma` | ~5-6 MB |

MTProto 스택(`gotd/td` 에 Telegram Desktop 을 흉내 내는 TLS 위장 리졸버를 더한 것)이 용량의 대부분을 차지합니다. CI 는 Linux 릴리스 바이너리를 **UPX** 로 압축합니다. UPX 는 시작 시 자체 압축 해제되며 오버헤드는 거의 없습니다. macOS 와 Windows 바이너리는 압축하지 않고 게시합니다. 패킹된 바이너리를 배포하고 싶지 않다면, 압축되지 않은 `-s -w` 빌드가 대안입니다.

## 사용법

모든 명령은 단일 JSON 오브젝트를 stdout 에 출력합니다(`"ok": true | false`). 단, `download --stdout` 은 예외로 오브젝트 자체를 출력합니다.

| 명령 | 용도 |
|---|---|
| `send-code --phone <number>` | 로그인을 시작한다. Telegram 이 로그인 코드를 보낸다 |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | 로그인을 완료한다 |
| `bot-login --token <token>` | 봇으로 로그인 (제한적) |
| `check-auth`(별칭 `status`) | 인증 상태를 보고한다 |
| `init-storage [--title <title>] [--channel-id <id>]` | 비공개 스토리지 채널을 생성하거나 재사용한다 |
| `upload --dir <path> [flags]` | 디렉터리의 파일을 청크로 업로드 |
| `upload --stdin --name <name>` | stdin에서 읽은 스트림을 단일 오브젝트로 업로드 |
| `download --ref <id> --out <path> [flags]` | 저장된 오브젝트를 다운로드한다 (재조립 및 무결성 검증됨) |
| `download --ref <id> --stdout` | 저장된 오브젝트를 stdout으로 쓴다 (페이로드는 stdout, 오류는 stderr) |
| `verify --ref <id>` | 저장된 오브젝트의 sha256 을 디스크에 쓰지 않고 다시 확인한다 (데이터 전송은 그대로 발생한다) |
| `delete --ref <id>[,<id>...]` | 저장된 항목을 하나 이상 삭제한다 (분할된 오브젝트의 파트도 포함) |
| `list-remote`(별칭 `list-backups`) | 저장된 항목을 나열한다 |
| `meta --ref <id>` | 다운로드하지 않고 한 항목의 저장된 메타데이터를 표시한다 |
| `usage` | 저장된 오브젝트 수와 바이트 수를 보고한다 |
| `version` (aliases `--version`, `-v`) | 빌드 버전과 커밋을 출력한다 |
| `logout` | Telegram 에서 세션을 종료하고 로컬에서도 삭제한다 |

## 구성(환경 변수)

| 변수 | 기본값 | 의미 |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | 상태 디렉터리(세션, 대상 설정, 로그) |
| `MTPROTO_STORE_TAG` | `MTPS` | 이 도구의 스토리지 채널을 표시하는 접미사 |
| `MTPROTO_STORE_LABEL` | (없음) | 업로드한 각 항목의 메타데이터에 `label`로 저장되는 선택적 이름 (`list-remote`에서 반환) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | my.telegram.org 에서 받은 자신만의 `api_id` |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | 자신만의 `api_hash` |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | 파트당 최대 MiB. 이보다 큰 파일은 여러 파트와 매니페스트로 분할된다 |
| `MTPROTO_STORE_THREADS` | `4` | 병렬 전송 스레드 수 |
| `MTPROTO_STORE_PART_KB` | `512` | 전송 파트 크기 (KiB 단위) |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (없음) | 옵트인 [age](https://age-encryption.org) 암호문구 (대칭 방식: 암호화와 복호화) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (없음) | age 암호를 환경이 아닌 파일에서 읽는다 (`/proc/<pid>/environ` 에 노출되지 않게 한다) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (없음) | 암호화 대상 age X25519 공개 키 (비대칭 방식) |
| `MTPROTO_STORE_AGE_IDENTITY` | (없음) | 복호화용 age X25519 비밀 키 또는 그 경로 |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (없음) | `1` 로 설정하면 암호화되지 않은 것은 저장도 복원도 모두 거부한다 |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | 전송 또는 목록 조회의 타임아웃 (초 단위) |

**암호화 참고:** Telegram 채널은 종단 간 암호화되지 않습니다. 암호문을 저장하려면 `MTPROTO_STORE_AGE_PASSPHRASE`(또는 `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, 또는 수신자)를 설정하세요. 그러면 페이로드는 서버로부터 비공개가 되지만, 캡션 메타데이터(이름, 크기, 레이블, 작업 ID, 업로드 시각)는 그렇지 않습니다. age 는 인증된 형식이므로 키가 틀리거나 변조가 있으면 잘못된 바이트를 내놓는 대신 복호화가 실패하며, 평문의 별도 해시는 저장되지 않습니다. 암호문구/키를 안전하게 보관하세요: 그것이 없으면 암호화된 오브젝트는 복구할 수 없습니다.

**서비스 약관 참고:** 내장 기본값은 공식 Telegram Desktop 클라이언트를 에뮬레이트합니다. 자신의 배포에서는 <https://my.telegram.org> 에서 자신만의 `api_id` / `api_hash` 를 발급받아 설정하고 Telegram 의 서비스 약관을 확인하세요. 계정을 어떻게 사용하는지는 전적으로 사용자의 책임입니다.

### 세션과 상태

상태 디렉터리는 도구가 실행과 실행 사이에 보관하는 모든 것을 `$MTPROTO_STORE_STATE` 아래에 저장합니다:

| 경로 | 내용 |
|---|---|
| `creds/telegram.session` | 인증된 **세션** |
| `dests/telegram.json` | 스토리지 채널 참조와 계정의 ID, 이름, 전화번호 |
| `staging/tg_auth.json` | 수명이 짧은 로그인 상태(`send-code` 와 `sign-in` 사이) |
| `staging/*.mtps` | 임시 업로드 파일, 업로드가 끝나면 삭제됨 |
| `logs/progress-*.json` | 작업별 진행 상황 |

**세션은 민감한 자격 증명입니다**: 이를 읽을 수 있는 사람은 누구나 비밀번호나 2FA 입력 없이 계정을 제어할 수 있습니다. 도구는 디렉터리를 `0700` 으로 생성하고(이미 있는 디렉터리의 권한은 그대로 둡니다) 세션을 `0600` 으로 기록하지만, 진짜 보호는 `MTPROTO_STORE_STATE` 를 *어디로* 향하게 하느냐에 달려 있습니다. 비공개 스토리지에 보관하세요. 특히 Android 에서는, (첫 잠금 해제 전에도 읽을 수 있는 `/data/adb` 같은) **기기 암호화(Device-Encrypted)** 스토리지보다, 사용자가 인증한 후에만 잠금이 해제되는 (`/data/misc_ce/<user>` 아래 같은) **자격 증명 암호화(Credential-Encrypted)** 스토리지를 우선하세요.

## 크레딧

이 도구의 핵심은 원래 **Ash ([@ash-iir](https://github.com/ash-iir))** 가 작성했으며, 그는 이 도구의 기반이 되는 컴파일형 MTProto 스토리지 클라이언트를 설계했습니다. 원본 작업에 대한 모든 공로는 그 작성자에게 돌아갑니다. 이 저장소는 그 작업을 추출하고 브랜드 요소를 제거하여 독립적이고 재사용 가능한 도구로 일반화한 것입니다.

## AI 에이전트

이 프로젝트는 AI 및 에이전트 기여자를 환영합니다. 이 도구는 헤드리스이며 스크립트로 구동할 수 있습니다: 모든 명령은 JSON 으로 응답하며(`"ok": true | false`), 이는 [CONTRACT.md](CONTRACT.md) 에 명세되어 있고 자동화를 위한 설명은 [docs/AI-AGENTS.md](docs/AI-AGENTS.md) 에 있습니다. 에이전트가 작성한 변경 사항도 사람의 것과 동일한 검토 기준을 적용받습니다, [CONTRIBUTING.md](CONTRIBUTING.md) 를 참조하세요.

## 문서

전체 문서는 [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki) 에 있으며, 언어당 한 페이지입니다. 기계가 읽을 수 있는 명령 계약은 [CONTRACT.md](CONTRACT.md) 에, 버전 기록은 [CHANGELOG.md](CHANGELOG.md) 에, 보고 지침은 [SECURITY.md](SECURITY.md) 에 있습니다. 명령 계약을 제외한 모든 위키 페이지가 번역되어 있으니, 페이지 상단에서 원하는 언어를 선택하세요.

## 함께 보기

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): 실제 Pixel 의 `build.prop` 데이터를 탐색할 수 있고 자동으로 업데이트되는 아카이브.

## 연락처

- https://victorgabriel.dev
- **프로젝트:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## 라이선스

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) 및 기여자들. [LICENSE](LICENSE) 를 참조하세요. 수정된 버전을 네트워크 서비스로 운영하면 그 소스를 제공할 의무가 발생합니다.

## 상표

Telegram 은 Telegram FZ-LLC 의 상표입니다. MTProto 는 Telegram 이 개발한 프로토콜입니다. 이 프로젝트는 독립적이며 Telegram 과 제휴하거나, Telegram 의 보증 또는 후원을 받지 않습니다. 그 밖의 모든 이름과 상표는 각 소유자의 재산입니다.

## 태그

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
