# 공식 파일만으로 Ubuntu 개발용 디스크를 만들 수 있는가?

Status: resolved
Type: prototype
Blocked by: 01

[01의 무인 부팅](01-local-builder.md#answer)에서 확인한 구성으로 기존 M4 빌더 ISO 없이 Ubuntu Base에서 SSH로 작업할 수 있는지 검증한다.

## 판정 기준

- 부팅 ISO에 없는 도구는 Alpine 공식 패키지로 확보하고, 두 번째 CD로 전달해 빌더 VM에서 네트워크 없이 검증하고 사용한다.
- 기존 빈 디스크 검사와 rootfs 전개 과정을 유지한다. Ubuntu Base를 설치한 디스크에서 두 CD를 분리하고 SSH로 접속한다.
- 기존 [Ubuntu 부팅 검사](../../../prototype/builder-iso/boot_test.go)로 권한, 패키지 관리자, 재부팅 후 작업 파일과 VM 식별자 유지를 확인한다.
- 로컬에서 검증한 범위, 정식 CLI에 남은 작업과 Windows에서 확인할 동작을 기록한다.

## Comments

- 공식 ISO에는 `sfdisk`와 `mke2fs`가 있고, 커널에 맞는 모듈은 `boot/modloop-virt`에 들어 있다. Dropbear, sudo, EXTLINUX, bsdtar와 초기 파일시스템 생성 도구는 별도로 확보해야 한다.
- [Alpine Virtual 3.25.1](01-local-builder.md#answer) 원본 71,303,168바이트와 Alpine 3.25의 추가 APK 22개 5,385,674바이트를 사용했다. 합계는 약 73.1 MiB다. 사용자 rootfs와 개발용 도구는 이 수치에서 제외했다.
- 개발 환경에서 `apk fetch`로 받은 패키지와 자체 스크립트를 두 번째 CD로 전달했다. 첫 시도에서 메모리로 부팅한 Alpine이 재부팅 시 사라질 패키지 설치를 거부했다. [apk의 메모리 설치 옵션](https://man.archlinux.org/man/apk.8.en)을 일회용 빌더 VM에만 적용했다. `apk verify --no-network`로 22개 모두 검증하고 `apk add --no-network --force-non-repository`로 설치했다. 서명 검증을 끄지 않았다.
- 초기 파일시스템을 gzip으로 압축한 실행은 Go 검사를 185.83초에 통과했지만 실행 중 검사 스크립트를 편집해 셸이 파일 끝을 다시 읽고 종료 코드 127을 반환했다. 다음 실행은 스크립트를 고정하고 `mkinitfs -C none`을 사용했다. 초기 파일시스템은 26,213,564바이트로 64 MiB 부팅 파티션에 커널과 함께 들어갔다.

## Answer

2026-12-26에 로컬 브랜치 `prototype/local-builder`의 `2aafea1`에서 재현할 수 있는 구성으로 성공했다. `prototype/local-builder/workspace.sh`와 `packages.sha256`에 절차와 실제 버전을 남겼다.

- VirtualBox 7.2.20의 `vbox-img`로 VISO를 파일로 만들고 외부 네트워크를 차단한 루트리스 Podman 안에서 QEMU TCG를 실행했다. 빌더 VM에 NIC를 연결하지 않았다. 기존 빈 디스크 검사를 통과한 512 MiB 테스트 디스크에 Ubuntu Base 24.04.5 amd64를 전개하고 `BOXDWEL OK`를 받았다.
- CD 두 장을 분리한 뒤 커널 `7.3.9-0-virt`로 부팅했다. SSH 공개키 접속, 터미널 할당, `sudo -n id -u`와 `apt-get -qq check`가 통과했다. 미등록 키와 비밀번호 인증은 거부됐다. 디스크를 다시 부팅해 SSH 호스트 키, 머신 ID와 작업 파일 보존을 확인했다.
- 디스크 구성부터 두 번째 종료까지 `TestOffline`은 96.09초에 통과했고 셸 종료 코드는 0이었다. 임시 키와 디스크는 정리했다. 실험 검사의 `go vet`와 Windows amd64 교차 빌드도 통과했다. 이 시간은 Windows 변환 속도를 나타내지 않는다.

[작업 지도](../map.md#decisions-so-far)에 따라 다음은 호환되는 공식 파일 목록과 캐시 갱신 기준을 정하고 Go CLI에 다운로드와 VISO 조립을 연결하는 일이다. 실제 Windows에서 첫 다운로드, 오프라인 재사용, VirtualBox의 VISO 직접 부팅, OVA 생성과 가져오기는 알파 일괄 검사에 남긴다.
