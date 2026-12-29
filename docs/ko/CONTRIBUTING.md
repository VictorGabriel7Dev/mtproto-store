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

# mtproto-store에 기여하기

mtproto-store 개선에 도움을 주셔서 감사합니다. 사람과 AI 또는 에이전트 기여자 모두 똑같이 환영하며 동일한 리뷰 기준을 적용받습니다 ([AI 에이전트](AI-AGENTS.md) 참고).

## 기본 규칙

- 큰 변경을 하기 전에 먼저 이슈를 열거나 아래 연락처로 문의하여 방향을 합의하세요.
- 범위를 좁게 유지하세요, 풀 리퀘스트 하나당 하나의 수정 또는 기능만 담으세요.
- 프로젝트 관례를 따르세요, 즉 관용적인 Go (`gofmt`, `go vet` 통과), [CONTRACT.md](../../CONTRACT.md)에 정의된 헤드리스 JSON 계약, 짧은 코드 주석, 그리고 모든 소스 파일(테스트 제외)에 포함된 프로젝트 배너입니다.
- 빌드는 항상 릴리스이며 디버그는 사용하지 않습니다.
- 번역은 발음 구별 부호를 보존해야 하며 (ASCII로 단순화 금지), `CHANGELOG.md`는 영어로만 작성합니다.

## 변경 사항 제출

1. 기본 브랜치(`main`)에서 포크하고 브랜치를 만드세요.
2. 변경한 뒤 사용 가능한 검사를 실행하세요, `gofmt`, `go vet ./...`, `go test ./...` 그리고 `python3 scripts/check-sync.py`입니다.
3. 풀 리퀘스트에 무엇을 왜 변경했는지 설명하세요. 커밋 메시지는 영어로 작성하세요.

## 문제 보고

- 버그: 사용 중인 플랫폼, 바이너리 버전, 재현 단계를 포함하여 이슈를 여세요.
- 보안 문제: 공개 이슈를 열지 마세요, [SECURITY.md](SECURITY.md)를 참고하세요.

## 연락처

- https://victorgabriel.dev
- **프로젝트:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
