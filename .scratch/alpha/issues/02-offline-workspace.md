# 공식 파일만으로 Ubuntu 개발용 디스크를 만들 수 있는가?

Status: claimed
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
