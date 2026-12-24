# Go CLI에서 변환과 임시 자원 정리 연결하기

Status: resolved
Type: task
Blocked by: 01

호스트 프로그램이 입력 검증부터 OVA 내보내기까지 안전하게 제어하는가?

## 판정 기준

- [명세](../spec.md)의 입력과 기본값을 반영한다. 잘못된 입력과 출력 경로 충돌은 원본을 변경하지 않고 처리한다.
- 임시 VM에 빌더 ISO, 입력용 VISO와 새 디스크를 연결한다. 명시적 성공과 정상 종료를 확인한 뒤 빌더 매체를 분리하고 개발용 설정을 적용해 내보낸다.
- 가짜 `VBoxManage`로 정상 흐름과 실패·취소 시 정리 범위를 검사한다. 불완전한 OVA를 성공으로 보고하지 않는다. Windows 실행 파일을 교차 빌드한다.

실제 VirtualBox에서의 동작 판정은 [06](06-windows-roundtrip.md)에서 한다.

## Comments

- 공개 인터페이스는 `boxdwel convert --rootfs … --public-key … --output …`다. `--user`, `--hostname`, `--ssh-port`는 명세의 기본값을 따른다. 먼저 입력 오류와 기존 출력 보존을 확인한다.
- 가짜 `VBoxManage`에서 명령 순서와 정상 종료, 실패·취소 시 정리할 자원 범위, 불완전한 내보내기를 확인한다. 실제 Windows 부팅과 NAT 포워딩은 06에서 판정한다.
- CLI가 읽기 전용으로 전달하는 VISO에는 rootfs, Ed25519 공개키 한 개, 사용자와 호스트 이름, 임시 VM 식별자가 들어간다. [BIOS의 DMI 제품명](https://docs.oracle.com/en/virtualization/virtualbox/7.2/user/AdvancedTopics.html)과 식별자가 일치하고 대상 디스크 전체가 비어 있어야 전개한다.
- QEMU의 수정된 빌더로 `alice@demo-vm`의 SSH, sudo, 재부팅 후 상태 유지와 네 가지 입력 거부를 확인했다. 512 MiB 실험 디스크에서 두 번의 부팅까지 64.09초가 걸렸다.
- Windows amd64 교차 빌드가 성공했다. 가짜 VBoxManage에서 정상 내보내기, 불완전한 파일, 체크섬 불일치, 성공 신호 누락, 비정상 종료, 취소, VM 등록 실패, 출력 경합, 정리 실패를 검사했다.
- Oracle Linux용 VBoxManage 7.2.20을 별도 프로필에서 실행했다. 실제 VISO를 `vbox-img createiso`로 읽고, 중첩 가상화가 필요한 `startvm`만 QEMU TCG로 대체했다. QEMU가 VirtualBox의 8 GiB VDI에 직접 기록했다. 다른 단계는 실제 VBoxManage를 호출했다.
- 만들어진 OVA 크기는 55,649,792바이트다. SHA-256은 `be98ce1e9e335ffc152c9fdb19caafc1263f1c1cb6d584d610202efdddc2c482`다. OVA에는 OVF, VMDK, SHA-256 목록이 담겼고 빌더 ISO와 VISO는 빠졌다. 두 번 가져온 뒤 각각 `Forwarding(0)="ssh,tcp,127.0.0.1,2222,,22"`가 남았다. 두 번째 VM의 규칙을 2223으로 바꿀 수 있었다.
- 가져온 두 VDI를 QEMU에서 부팅했다. SSH 호스트 키와 머신 ID는 서로 달랐다. Ubuntu Base의 키링으로 [noble InRelease](https://archive.ubuntu.com/ubuntu/dists/noble/InRelease) 서명과 패키지 목록의 해시를 대조하고, [make 4.3-4.1build2](https://archive.ubuntu.com/ubuntu/pool/main/m/make-dfsg/make_4.3-4.1build2_amd64.deb)를 검증했다. 첫 VM에 SSH로 전송해 apt로 설치한 뒤 재부팅해 `GNU Make 4.3`과 작업 파일을 확인했다. 두 번째 VM에는 해당 도구와 작업 파일이 없었다.
- 테스트 프로필에서 두 임시 VM과 디스크를 정리하고 VM·하드 디스크·DVD 목록이 비었음을 확인했다. 실험용 개인키도 제거했다. VM 등록 해제 실패 시에는 VM에 연결된 파일을 지우지 않고 보존 경로를 표시한다.

## Answer

2026-12-24에 Go CLI로 Ubuntu Base 24.04.5의 OVA를 생성하고 Linux의 VirtualBox와 QEMU를 조합해 가져오기와 SSH 작업을 확인했다. [작업 지도](../map.md#decisions-so-far)에 따라 다음은 [05 캐시](05-boot-cache.md)다. Windows의 실제 VirtualBox 부팅·VISO·NAT 동작은 [06](06-windows-roundtrip.md)에서 확인한다.
