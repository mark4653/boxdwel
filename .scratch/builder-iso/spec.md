# boxdwel 첫 버전 명세

## 사용자가 얻는 결과

Windows에서 공식 리눅스 rootfs를 내려받은 개발자가 boxdwel로 OVA 하나를 만든다. VirtualBox에 직접 가져와 부팅한 뒤 게스트 콘솔에 명령을 입력하지 않고 Windows 터미널에서 SSH로 접속한다. 배포판의 패키지 관리자로 개발 도구를 설치하고, 재부팅해도 작업 파일과 설치한 도구가 남는다.

첫 검증 입력은 Ubuntu Base x86_64의 로컬 `.tar.gz` 파일로 잡는다. Alpine 빌더 ISO는 변환 도구다. 두 번째 입력 후보인 Alpine rootfs와 역할이 다르다. 용어는 [용어집](../../GLOSSARY.md)을 따른다.

## 변환과 첫 접속

1. 사용자가 원본 rootfs, SSH 공개키와 출력 경로를 지정한다. 사용자 이름은 `developer`, 호스트 이름은 입력 파일명에서 유도한 값, SSH 호스트 포트는 `2222`가 기본값이다. 세 값은 변경할 수 있다.
2. 공통 부팅 구성 요소가 있으면 로컬에서 재사용하고, 없으면 확보한다. 온라인 갱신을 요청하면 캐시가 있어도 최신 버전을 확인한다. 갱신에 실패하면 이전 캐시를 보존하고 변환을 중단한다. 게스트 패키지는 갱신하지 않는다.
3. Go CLI가 VirtualBox에서 네트워크를 끈 임시 빌더 VM을 실행한다. 빌더는 입력을 읽기 전용으로 받아 새 가상 디스크에 전개하고 공통 커널, 최소 초기화 환경, SSH와 계정을 구성한다. 같은 이름의 계정이 이미 있으면 기존 권한을 바꾸지 않고 다른 이름을 요청한다.
4. 빌더가 성공을 알리고 정상 종료하면 빌더 매체와 입력을 분리하고 개발용 VM 설정과 디스크만 OVA로 내보낸다. 실패하거나 취소해도 원본, 기존 산출물과 무관한 VM을 보존한다. 변환용 임시 자원을 정리한다.
5. 사용자가 OVA를 가져와 부팅하면 VM은 네트워크와 SSH를 준비한다. 기본 접속 명령은 `ssh -p 2222 developer@127.0.0.1`이다. NAT 포워딩은 로컬 호스트에만 열고 공개키 인증만 허용한다. 개인키는 입력받지 않는다.
6. 개발 계정은 초기 비밀번호 없이 `sudo`를 사용할 수 있다. 같은 OVA를 다시 가져오면 새 VM은 고유한 SSH 호스트 키와 머신 ID를 생성한다. 기존 VM은 재부팅해도 두 값을 유지한다. 포트 충돌은 사용자가 VirtualBox에서 조정한다.

## 마일스톤과 판정 기준

| 검토 시점 | 이슈 | 사용자와 검토할 결과 |
| --- | --- | --- |
| M1 빌더 | [01 무인 부팅](issues/01-unattended-boot.md) | QEMU에서 정상 입력과 누락 입력을 구분하는 빌더 ISO와 실행 기록 |
| M2 개발 환경 | [02 디스크](issues/02-bootable-disk.md), [03 SSH](issues/03-ssh-workspace.md) | Ubuntu Base에 SSH로 접속해 관리 작업을 수행하고 재부팅 후 작업을 이어간 결과 |
| M3 첫 OVA | [04 변환 CLI](issues/04-convert-cli.md), [05 캐시](issues/05-boot-cache.md), [06 Windows 통합](issues/06-windows-roundtrip.md) | Windows에서 입력부터 OVA 생성, 두 번의 가져오기, SSH 접속까지 한 번에 확인한 보고서 |
| M4 호환성과 복구 | [07 두 번째 배포판과 복구](issues/07-portability-recovery.md) | Alpine에서 확인한 공통 지원 범위와 실패 시 원본·기존 VM·캐시 보존 결과 |

검토는 마일스톤 단위로 묶는다. 각 이슈의 실제 선행 조건은 [작업 지도](map.md)에 정리한다. 호스트 결과를 기다리는 동안에도 별개 작업은 계속한다.

## 범위와 미결 사항

CLI의 책임은 OVA 생성까지다. 생성된 VM 관리, 기존 VM 커널 갱신과 데이터 이전, OCI 이미지 직접 입력, systemd 서비스 호환성은 첫 버전에서 제외한다. Docker는 선택 검증 대상이다. Windows 외 호스트와 ARM 지원은 검증된 조합만 명시한다.

[빌더 실험](../../prototype/builder-iso/README.md)에서는 Alpine의 `linux-virt` 커널과 sudo를 사용했다. [Windows 통합 검사](issues/06-windows-roundtrip.md#answer)에서 OVA를 가져온 뒤 기본 포트 포워딩이 유지되는 것을 확인했다. 빌더에서 복사하는 SSH 서버와 sudo의 갱신은 [알파의 갱신 범위](../alpha/spec.md#알파의-갱신-범위)를 따른다.

설계 근거는 [변환 범위](../../docs/adr/0001-rootfs-to-ova.md), [공통 커널](../../docs/adr/0002-shared-kernel-and-minimal-init.md), [갱신](../../docs/adr/0003-update-scope.md), [SSH와 VM 식별](../../docs/adr/0004-ssh-and-vm-identity.md), [구현 및 검증 환경](../../docs/adr/0005-go-cli-and-host-testing.md)에 있다.
