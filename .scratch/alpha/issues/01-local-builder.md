# 공식 Alpine 파일로 빌더 VM을 무인 부팅할 수 있는가?

Status: resolved
Type: prototype

boxdwel이 만든 ISO를 배포하지 않고 호스트에서 확보한 공식 파일과 자체 스크립트로 변환을 시작할 수 있는지 알아본다. [알파 배포 목표](../spec.md#배포와-호환성)에 맞춰 Windows 사용자가 WSL, Docker, Podman을 별도로 준비하지 않아도 되는 경로를 찾는다.

## 판정 기준

- 호스트에서 공식 Alpine x86_64 부팅 파일을 확보하고 무결성을 확인한다. 기존 M4 빌더는 그대로 둔다.
- VirtualBox의 VISO 구성으로 스크립트를 전달한다. 로컬에서는 가상 CD 내용을 ISO 파일로 만들어 네트워크를 끈 QEMU에서 부팅한다.
- 키보드 입력 없이 변환 스크립트가 읽기 전용 입력을 확인하고 정상 입력과 누락을 구별해 시리얼로 알린 뒤 종료한다. 같은 파일로 두 번째 실행을 오프라인에서 할 수 있어야 한다.
- 실제 VirtualBox에서 확인할 항목과 OVA 생성까지 남은 작업을 기록한다. 새 방식으로의 CLI 전환과 기존 빌더 제거는 이번 실험에서 제외한다.

## Comments

- [현재 프로토타입](../../../prototype/builder-iso/README.md)은 빌드 시 Podman에서 패키지를 설치하고 자체 ISO를 만든다. 이번에는 사용자에게 전달할 스크립트와 개발용 검증 도구를 구분한다.
- [Alpine Virtual 3.25.1 x86_64 공식 ISO](https://dl-cdn.alpinelinux.org/alpine/v3.25/releases/x86_64/alpine-virt-3.25.1-x86_64.iso.sha256)의 SHA-256은 `898a1dbca84095f8d154feb34c190d2e7d0c158057bf4013b41b666212d57352`다. ISO의 초기화 스크립트가 부팅 매체에서 `*.apkovl.tar.gz` 설정 파일을 찾는다. 두 번째 CD의 설정으로 빌더 VM의 `/etc/inittab`에서 우리 스크립트를 실행한다.

## Answer

2026-12-26에 확인했다. 원본 ISO를 고칠 필요가 없었다. 로컬 브랜치 `prototype/local-builder`의 `0b690c0`에 실험용 스크립트와 재현 절차를 남겼다.

- VirtualBox 7.2.20의 `vbox-img createiso`로 [VISO](https://docs.oracle.com/en/virtualization/virtualbox/7.2/user/AdvancedTopics.html)를 두 번째 CD로 만들었다. QEMU TCG에 메모리 1 GiB와 CD 두 장만 연결했다. 두 CD는 모두 읽기 전용으로 마운트됐고 네트워크 인터페이스는 루프백만 있었다.
- 첫 실행은 입력 내용을 확인하고 `BOXDWEL OK`를 출력했다(19.11초). 같은 캐시로 입력을 생략한 실행은 `BOXDWEL MISSING_INPUT`을 출력했다(18.63초). 두 번 모두 키보드 입력 없이 종료 코드 0으로 끝났다. 호스트는 시리얼 신호로 두 결과를 구분한다.
- [작업 지도](../map.md#decisions-so-far)에 따라 다음은 [02 오프라인 디스크 구성과 SSH](02-offline-workspace.md)다. Windows VirtualBox의 VISO 직접 연결은 알파 호스트 검사에 포함한다.
