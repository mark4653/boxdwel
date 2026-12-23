# 첫 부팅부터 SSH로 작업하기

Status: resolved
Type: prototype
Blocked by: 02

최소 rootfs에서 콘솔 입력 없이 [접속 정책](../../../docs/adr/0004-ssh-and-vm-identity.md)을 구현할 수 있는가?

## 판정 기준

- 로컬 부팅 후 지정한 공개키로 접속한다. 미등록 키와 비밀번호 접속은 거부한다. 기존 계정과 이름이 겹치면 권한을 바꾸지 않고 실패한다.
- 검증된 도구로 일반 사용자에게 비밀번호 없는 `sudo`를 제공하고 관리 명령을 실행한다. `sudo`가 없는 입력에서 해결하지 못한 제약은 기록한다. 자체 권한 상승 프로그램으로 우회하지 않는다.
- SSH 세션에서 파일을 만들고 재부팅한 뒤 다시 접속한다. 파일, SSH 호스트 키와 머신 ID가 유지되어야 한다.

## Comments

- 이슈 02의 디스크(`8c7a83b`)는 Ubuntu 셸까지 실행했지만 새 접속 검사에서 `disk did not reach SSH readiness`로 실패했다. 이번 실험에서는 `switch_root`로 Ubuntu에 진입해 BusyBox init이 네트워크와 SSH를 시작한다.
- Ubuntu Base 원본에는 SSH 서버와 `sudo`가 없다. Alpine 공식 패키지의 Dropbear `2026.95-r0`, sudo `1.9.17_p2-r4`와 필요한 musl 라이브러리를 빌더에 미리 담는다. sudoers 구문은 이미지 제작 때 `visudo -cf`로 검사한다.
- 네트워크가 없는 컨테이너 안에서 테스트 전용 Ed25519 키를 생성한다. 빌더 VM은 네트워크가 없고 개발용 VM의 포트는 컨테이너 안에서만 `127.0.0.1:2222`에 연결한다. 입력 ISO에는 공개키만 담는다.
- 외부 연결을 제한한 QEMU에서 DHCP 응답에 기본 게이트웨이가 없었다. 게이트웨이와 DNS는 값이 있을 때만 설정하고 설정용 스크립트가 완료된 경우에만 SSH를 시작한다.
- 명령 전용 접속은 성공했지만, 처음에 의사 터미널을 강제한 자동 검사에서 인증 직후 `open /dev/tty failed`가 발생했다. SSH 클라이언트의 표준 입력을 프로세스 종료까지 유지하자 같은 ISO에서 터미널과 `sudo`, `apt-get check`가 동작했다.

## Answer

2026-12-23에 로컬 브랜치 `prototype/bootable-rootfs`의 [M2 실험](../../../prototype/builder-iso/README.md)에서 Ubuntu Base 24.04.5로 SSH 작업을 시작하고 재부팅 후 이어 갔다. 빌더와 개발용 VM의 두 번의 부팅을 합쳐 62.08초가 걸렸다.

- 두 번 모두 OpenSSH 클라이언트가 터미널을 할당해 `developer`(UID 1000)로 접속했다. `sudo -n id -u`는 0을 반환했고 `sudo -n apt-get -qq check`도 성공했다. 외부 저장소에서 패키지를 설치하는 동작은 확인하지 않았다.
- 첫 부팅에서 미등록 키와 비밀번호 인증을 각각 시도했을 때 서버는 공개키 방식만 제시했고 두 시도 모두 실패했다.
- SSH에서 `~/work`를 만들고 VM을 정상 종료했다. 같은 디스크로 새 QEMU 프로세스를 띄우고 첫 호스트 키를 엄격히 확인해 다시 접속했다. 작업 파일의 내용과 32자리 머신 ID가 그대로였다.
- 파일 누락, 경로 이탈, 두 개의 공개키, 다른 UID로 이미 등록된 `developer`를 각각 거부했다. 계정 충돌 검사는 권한이나 계정 파일을 수정하기 전에 실행한다.
- 로컬 통합 검사 5개와 단위 테스트 4개가 통과했다. `dist/m2/builder.iso`의 SHA-256은 `18617e5a7fa9128fa019ed2168a79d5f250559ee9c48f5d821f6059eb5c334db`다.

Alpine에서 복사한 sudo와 Dropbear는 Ubuntu의 패키지 관리자가 갱신하지 않는다. 이 방식을 출시용으로 확정하지 않았다. 다른 배포판과 이미 sudo가 설치된 입력은 별도 검토가 필요하다.

[작업 지도](../map.md#decisions-so-far)의 다음 구현은 [04 Go CLI](04-convert-cli.md)와 [05 공통 부팅 구성 요소 캐시](05-boot-cache.md)다. Windows VirtualBox에서 OVA 변환과 가져오기, 별도 인스턴스의 식별자 분리는 [06](06-windows-roundtrip.md)에서 확인한다.
