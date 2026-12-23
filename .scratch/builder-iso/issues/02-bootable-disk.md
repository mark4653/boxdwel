# 입력 rootfs를 공통 커널로 부팅하기

Status: resolved
Type: prototype
Blocked by: 01

Ubuntu Base를 배포판별 설치 과정 없이 독립적으로 부팅할 수 있는가?

## 판정 기준

- 공식 배포판 커널의 출처와 버전, 검증 방법을 기록한다. 빌더와 대상의 부팅 구성 요소를 구분한다.
- 읽기 전용 입력을 빈 가상 디스크에 전개한다. 소유권, 실행 권한과 심볼릭 링크를 보존하며 대상 경로 밖으로 쓰는 입력은 거부한다.
- QEMU에서 빌더와 입력 매체를 제거한 뒤 대상 디스크만으로 부팅한다. 사용자 rootfs의 파일을 읽고 최소 초기화 과정이 시작된 증거를 시리얼 출력에 남긴다.

## Comments

- 입력은 [Ubuntu Base 24.04.5 amd64](https://cdimage.ubuntu.com/ubuntu-base/releases/24.04/release/)다. 원본의 SHA-256 `e77b6f10c2590cef872b33ee9f635a0e3fd1f57fb074c0e52b5c7f56147a0c86`을 [공식 목록](https://cdimage.ubuntu.com/ubuntu-base/releases/24.04/release/SHA256SUMS)과 대조했다.
- Alpine 3.25.1 x86_64의 `apk`가 기본 신뢰 키로 검증한 `linux-virt-7.3.11-r0`을 사용했다. `/boot/vmlinuz-virt`의 SHA-256은 `d451c18382697c9c004c51b47f3123ad74c3c3cac9eb381768262f6e08bde413`이다. 빌더와 대상의 초기 파일시스템을 구분한다. 디스크 도구와 CD 드라이버는 빌더에만 둔다.
- QEMU TCG에서 BusyBox의 바이트 단위 비교가 오래 걸려 GNU `cmp`로 변경했다. 두 경우 모두 쓰기 전에 실험용 VM 표시, 디스크 크기, 디스크 전체가 비어 있는지 확인한다.

## Answer

2026-12-23에 로컬 브랜치 `prototype/bootable-rootfs`의 [부팅 실험](../../../prototype/builder-iso/README.md)에서 Ubuntu Base를 별도의 배포판 설치 절차 없이 부팅했다.

- QEMU 11.1.4 TCG, BIOS, 메모리 512 MiB에서 빌더가 읽기 전용 입력을 전개하고 `BOXDWEL OK`와 함께 정상 종료했다. 빌더 ISO, 입력 ISO와 외부 커널 없이 두 번째 QEMU 프로세스를 시작했다. 전개부터 대상 종료까지 41.67초가 걸렸다.
- 대상 초기화 프로그램에서 `TARGET kernel 7.3.11-0-virt`를 출력했다. Ubuntu의 `/bin/sh`로 읽은 `ID=ubuntu`, `VERSION_ID="24.04"`, `0:42 2755 /usr/bin/chage`, `/bin → usr/bin`이 원본과 일치했다.
- 파일 누락은 `BOXDWEL MISSING_INPUT`, `../outside`를 담은 아카이브는 `BOXDWEL INVALID_ARCHIVE`로 거부했다. 시리얼 판정 단위 테스트 4개도 통과했다.

[작업 지도](../map.md#decisions-so-far)의 다음 단계는 [03 첫 SSH 접속](03-ssh-workspace.md)이다. VirtualBox와 VISO는 미검증이다.
