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

# 보안 정책

## 지원 버전

mtproto-store는 가장 최근에 릴리스된 버전만 지원합니다. 보고하기 전에 최신 릴리스에서 재현해 주세요.

## 취약점 보고

아래 연락처 중 하나를 통해 비공개로 보고해 주세요. 보안 문제는 공개 이슈로 열지 말아 주세요. 바이너리 버전, 사용 중인 플랫폼, 재현 단계를 포함해 주세요.

## 처리 관련 참고 사항

- 로컬 세션 파일은 민감한 자격 증명입니다, 이 파일을 읽을 수 있는 사람은 비밀번호나 2FA 확인 없이 계정을 제어할 수 있습니다. 유출된 세션은 계정 전체가 침해된 것으로 간주하고 `logout` 을 실행하여 종료하세요. 응답이 `"revoked": true` 가 아니면 Telegram 이 종료를 확인하지 않은 것이므로, Telegram 앱의 기기 목록에서 해당 세션을 종료하세요.
- Telegram 채널은 종단 간 암호화되지 않습니다. 선택적인 age 암호화는 서버로부터 페이로드를 보호하지만 캡션 메타데이터(이름, 크기, 레이블, 작업 ID, 업로드 시각)는 암호화되지 않습니다. age 는 인증된 형식이므로 저장된 암호문이 변조되면 잘못된 평문을 내놓는 대신 복호화가 실패합니다. 캡션에는 평문의 해시가 저장되지 않습니다.
- **암호화되지 않은** 오브젝트의 무결성은 캡션에 기록된 `sha256` 에 의존하며, 채널에 게시할 수 있는 사람이라면 누구나 이 값을 쓸 수 있습니다. 의도한 사용 방식(본인만 관리하는 비공개 채널)에서는 충분합니다. 채널을 다른 사람과 공유한다면 암호문구를 사용한 age 암호화를 적용하고 `MTPROTO_STORE_REQUIRE_ENCRYPTION=1` 을 설정하여 다른 사람이 게시한 암호화되지 않은 오브젝트가 거부되도록 하세요. 또한 오브젝트의 이름과 크기는 모든 채널 구성원에게 보인다고 간주하세요.
- `MTPROTO_STORE_AGE_PASSPHRASE` / `MTPROTO_STORE_AGE_IDENTITY` 로 전달한 암호문구나 신원 키는 프로세스를 조사할 수 있는 사람이라면 누구나 프로세스 환경(`/proc/<pid>/environ`)에서 읽을 수 있습니다. 공유 호스트에서는 `MTPROTO_STORE_AGE_PASSPHRASE_FILE` 또는 신원 파일을 사용하세요. 명령 인수(`--code`, `--password`, `--token`)도 명령이 실행되는 동안 똑같이 읽을 수 있습니다.

## 연락처

- https://victorgabriel.dev
- **프로젝트:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **E-mail:** contato@victorgabriel.dev
