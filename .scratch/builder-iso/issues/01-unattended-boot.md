# 빌더 VM의 무인 부팅과 작업 결과 전달 검증

Status: resolved
Type: prototype

AlmaLinux 게스트에서 QEMU TCG로 Alpine 빌더 ISO를 부팅해 사용자 입력 없이 성공과 실패를 구분할 수 있는가?

## 실험

QEMU TCG 실행 가능성을 확인한다. Alpine 공식 패키지로 빌더 ISO를 만들고 작은 파일을 읽는 작업을 넣는다. 네트워크를 끄고 일반 입력 ISO를 연결해 화면 없이 부팅한다. Go로 시리얼 출력의 성공과 실패를 판정한다.

## 판정 기준

- 입력 파일이 있으면 빌더가 파일 내용을 확인하고 성공 신호를 보낸 뒤 정상 종료한다.
- 입력 파일이 없으면 호스트가 실패를 보고한다. 성공 신호 없는 종료와 시간 초과도 실패로 처리한다.
- 각 실행이 끝나면 이번 실험에서 생성한 임시 VM과 작업 파일만 정리한다. 원본 입력과 기존 VM은 유지한다.

성공 신호 누락과 시간 초과는 로컬 판정 테스트로 확인한다. VirtualBox와 VISO의 실제 동작은 [06](06-windows-roundtrip.md)에서 확인한다.

## Comments

- `prototype/builder-iso`에서 Go 판정 함수가 시리얼 출력과 실행 오류를 받아 성공, 입력 누락, 신호 누락과 시간 초과를 구분하는지 검사한다. 이 검사만으로 부팅 여부를 판정하지 않는다.
- 실제 ISO 부팅은 네트워크를 끈 QEMU TCG에서 입력 파일이 있는 경우와 없는 경우로 확인한다. 결과는 VirtualBox 동작과 구분한다.

## Answer

2026-12-23에 AlmaLinux x86_64 게스트에서 두 경우 모두 사용자 입력 없이 부팅과 종료에 성공했다. [실행 방법](../../../prototype/builder-iso/README.md)과 코드는 로컬 브랜치 `prototype/builder-iso`의 커밋 `1bfe233`에 있다.

- 환경은 루트리스 Podman, Alpine 3.25.1, QEMU 11.1.4 TCG, BIOS, 메모리 256 MiB다. 가상 NIC와 하드 디스크는 연결하지 않았다.
- 정상 입력은 7.29초 만에 `BOXDWEL OK`를, 파일 누락은 7.95초 만에 `BOXDWEL MISSING_INPUT`을 출력했다. 두 경우 모두 `reboot: Power down`과 QEMU 종료 코드 0을 확인했다.
- 로컬 Go 테스트 4개가 통과했다. 성공 신호가 이미 있어도 시간 초과가 우선하며 신호 누락, 잘림과 중복은 실패한다.
- 실행 뒤 임시 컨테이너와 작업 폴더가 정리됐다. 생성한 `dist/builder.iso`는 19,640,320바이트이며 이 빌드의 SHA-256은 `4765e228d94b62c38abea49e05194b67d53fdc2b292cd5ecbb06ad49c6b531c6`이다.

[작업 지도에 기록한 결정](../map.md#decisions-so-far)에 따라 다음 작업은 [02 대상 디스크 부팅](02-bootable-disk.md)이다. Windows VirtualBox와 VISO는 미검증이다.
