# 첫 OVA 작업 지도

## Notes

[명세](spec.md)의 마일스톤은 검토 시점이다. 작업 순서는 각 이슈의 `Blocked by`로 판단한다. [검증 지침](../../docs/agents/development.md)에 따라 Windows 실행은 06에서 묶는다.

- 01 → 02 → 03으로 로컬 부팅과 SSH를 확인한다.
- 04는 01 이후 진행할 수 있고, 05는 독립적이다.
- 03, 04, 05의 결과를 06에서 통합한다. 07은 03, 05가 끝나면 06의 결과를 기다리지 않고 진행할 수 있다.

## Decisions-so-far

- [Go CLI와 Windows 호스트 검증](../../docs/adr/0005-go-cli-and-host-testing.md)을 채택했다. 공유 폴더로 실행 파일과 결과를 교환한다.
- 빌더는 Alpine Live ISO로 실험한다. QEMU TCG는 로컬 검증 도구이며 사용자의 실행 환경에는 요구하지 않는다.
- [01 실험 결과](issues/01-unattended-boot.md#answer)에서 두 입력을 구분하고 정상 종료했다. 로컬 부팅 검증에는 루트리스 Podman 안의 QEMU TCG를 사용하고 시리얼 결과와 VM 종료 상태를 함께 판정한다.
- [02 디스크 부팅](issues/02-bootable-disk.md#answer)에서 Alpine `linux-virt` 커널로 Ubuntu Base 24.04.5를 부팅했다. 빌더와 대상은 커널을 공유하고 초기 파일시스템을 분리한다.

## Fog

- 03에서 최소 rootfs의 권한 상승 방법을 검증한다.
- 06에서 VISO 입력과 OVA를 가져온 뒤의 NAT 포워딩을 확인한다.
