# 첫 OVA 작업 지도

## Notes

[명세](spec.md)의 마일스톤은 검토 시점이다. 작업 순서는 각 이슈의 `Blocked by`로 판단한다. [검증 지침](../../docs/agents/development.md)에 따라 Windows 실행은 06에서 묶는다.

- 01 → 02 → 03으로 로컬 부팅과 SSH를 확인한다.
- 04는 01 이후 진행할 수 있고, 05는 독립적이다.
- 03, 04, 05의 결과를 06에서 통합한다. 07은 03, 05가 끝나면 06의 결과를 기다리지 않고 진행할 수 있다.

## Decisions-so-far

- [Go CLI와 Windows 호스트 검증](../../docs/adr/0005-go-cli-and-host-testing.md)을 채택했다. 공유 폴더로 실행 파일과 결과를 교환한다.
- 빌더는 Alpine Live ISO로 실험한다. QEMU TCG는 로컬 검증 도구이며 사용자의 실행 환경에는 요구하지 않는다.

## Fog

- 01에서 현재 게스트의 QEMU TCG 실행 가능성과 빌더의 결과 전달을 확인한다.
- 02와 03에서 커널 공급처와 최소 rootfs의 권한 상승 방법을 검증한다.
- 06에서 VISO 입력과 OVA를 가져온 뒤의 NAT 포워딩을 확인한다.
