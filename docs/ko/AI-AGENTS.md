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

# AI 에이전트를 위하여

mtproto-store 는 사람뿐만 아니라 스크립트와 에이전트에 의해 구동되도록 만들어졌습니다. 이 페이지는 자동화된 호출자를 위한 간략한 계약입니다. 완전하고 권위 있는 명세는 [CONTRACT.md](../../CONTRACT.md) 에 있습니다.

## 한 단락으로 보는 계약

모든 명령은 정확히 하나의 JSON 오브젝트를 stdout 에 출력하며 그 외에는 아무것도 출력하지 않습니다. 그 오브젝트는 항상 불리언 `ok` 를 담고 있습니다. 성공 시 `ok` 는 `true` 이고 명령별 필드가 존재합니다. 실패 시 `ok` 는 `false` 이고, 안정적인 오류 코드 `code` 와 사람이 읽는 `message` 가 설정되며, 프로세스는 0 이 아닌 코드로 종료합니다. stdout 을 JSON 으로 파싱하고, `ok` 에 따라 분기하며, 사람이 읽는 텍스트를 절대 긁어내지 마세요. 유일한 예외는 `download --stdout` 입니다. 오브젝트의 바이트를 stdout 에 쓰고, 성공 시 JSON 을 출력하지 않으며, 오류 객체는 stderr 로 보냅니다.

## 안전하게 구동하기

- 각 명령을 호출하기 전에 그 명령의 정확한 필드와 오류 코드를 [CONTRACT.md](../../CONTRACT.md) 에서 읽으세요.
- `MTPROTO_STORE_STATE` 를 비공개 스토리지로 향하게 하세요: 그곳에는 전체 계정 자격 증명인 세션이 보관됩니다.
- `send-code` 다음 `sign-in` 을 2단계 로그인으로 취급하세요, 수명이 짧은 상태는 그 사이에 상태 디렉터리 아래에 존재합니다.
- 큰 입력에 대해 도구는 오브젝트를 여러 파트와 매니페스트로 분할하므로, 호출자는 개별 파트가 아니라 반환된 단일 핸들로 작업합니다.
- 암호문을 저장하려면 `MTPROTO_STORE_AGE_PASSPHRASE`(또는 수신자)를 설정하고 키를 보관하세요, 그것이 없으면 데이터를 복구할 수 없습니다.
- Telegram 스로틀링 시 FLOOD_WAIT 백오프를 예상하고, 긴 작업에는 넉넉한 타임아웃(`MTPROTO_STORE_TIMEOUT_SEC`)을 부여하세요.
- `verify` 는 끝까지 실행되면 오브젝트가 손상되었더라도 `ok: true` 를 반환합니다. `verified` 도 확인하세요.

## 에이전트로서 기여하기

에이전트가 작성한 변경 사항도 환영하며 사람의 것과 동일한 검토 기준을 적용받습니다. [CONTRIBUTING.md](../../CONTRIBUTING.md) 를 따르세요: 범위를 좁게 유지하고, JSON 계약을 안정적으로 유지하며, `gofmt`, `go vet ./...`, `go test ./...` 및 `python3 scripts/check-sync.py` 를 실행하고, 풀 리퀘스트는 영어로 작성하세요.
