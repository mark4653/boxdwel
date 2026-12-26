# 공식 Alpine 파일로 빌더 VM을 무인 부팅할 수 있는가?

Status: claimed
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
