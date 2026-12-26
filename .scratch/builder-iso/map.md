# 첫 OVA 작업 지도

## Notes

[명세](spec.md)의 마일스톤은 검토 시점이다. 작업 순서는 각 이슈의 `Blocked by`로 판단한다. [검증 지침](../../docs/agents/development.md)에 따라 Windows 실행은 06에서 묶는다.

- 01 → 02 → 03으로 로컬 부팅과 SSH를 확인한다.
- 04는 01 이후 진행할 수 있고, 05는 독립적이다.
- 03, 04, 05의 결과를 06에서 통합한다. 07은 03, 05가 끝나면 06의 결과를 기다리지 않고 진행할 수 있다.
- 06과 07을 마치면 08에서 파일 보존과 실패 처리를 검토한다.

## Decisions-so-far

- [Go CLI와 Windows 호스트 검증](../../docs/adr/0005-go-cli-and-host-testing.md)을 채택했다. 공유 폴더로 실행 파일과 결과를 교환한다.
- 빌더는 Alpine Live ISO로 실험한다. QEMU TCG는 로컬 검증 도구이며 사용자의 실행 환경에는 요구하지 않는다.
- [01 실험 결과](issues/01-unattended-boot.md#answer)에서 두 입력을 구분하고 정상 종료했다. 로컬 부팅 검증에는 루트리스 Podman 안의 QEMU TCG를 사용하고 시리얼 결과와 VM 종료 상태를 함께 판정한다.
- [02 디스크 부팅](issues/02-bootable-disk.md#answer)에서 Alpine `linux-virt` 커널로 Ubuntu Base 24.04.5를 부팅했다. 빌더와 대상은 커널을 공유하고 초기 파일시스템을 분리한다.
- [03 첫 SSH 접속](issues/03-ssh-workspace.md#answer)에서 Alpine의 BusyBox init, Dropbear와 sudo로 Ubuntu Base의 터미널 접속과 재부팅 후 작업 보존을 확인했다.
- [04 변환 CLI](issues/04-convert-cli.md#answer)로 Linux용 VBoxManage에서 OVA 내보내기와 두 번의 가져오기를 확인했다. 부팅은 QEMU가 맡았다.
- [05 캐시](issues/05-boot-cache.md#answer)는 동봉본 또는 HTTPS 공급원에서 확인한 ISO를 재사용한다. `--refresh` 실패 시 직전 캐시를 보존하고 변환을 중단한다.
- [06 Windows 통합](issues/06-windows-roundtrip.md#answer)에서 Windows x64와 VirtualBox 7.2.22로 M3 빌더의 9단계 검사를 통과했다. Ubuntu Base로 만든 OVA를 두 번 가져와 NAT 포워딩, SSH와 sudo, VM별 호스트 키와 머신 ID를 확인했다.
- [07 호환성과 복구](issues/07-portability-recovery.md#answer)에서 한 빌더로 Ubuntu Base와 Alpine 미니 rootfs를 부팅했다. 파일 구조에 따라 musl과 계정 파일을 처리한다. 디스크 기록 중 취소하거나 연결에 실패해도 기존 자원을 보존하고 임시 매체 등록을 해제했다.
- [08 통합 전 검토](issues/08-merge-review.md#answer)에서 최소 rootfs 부팅, 게스트 파일 보존, 등록이 불확실한 VM 보호, 캐시 복구와 검사 결과 판정을 수정했다. 2026-12-26에 사용자와 검토한 `0ff39c4`를 `main`에 통합했다. 이후 진행 상황은 [알파 작업 지도](../alpha/map.md#notes)에 기록한다.
- 후속 알파에서는 [기존 권한 관리 도구를 우선 사용](../alpha/spec.md#개발-계정의-관리자-권한)한다. 기존 OVA와 VM에 복사한 구성 요소의 갱신은 [알파 이후](../alpha/map.md#알파-이후)로 미뤘다.

## Fog

- M4 공통 빌더로 Ubuntu Base와 Alpine을 부팅한 환경은 로컬 QEMU다. Windows에서 확인한 범위는 M3 빌더와 Ubuntu Base다.
