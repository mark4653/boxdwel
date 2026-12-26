# 프로토타입 통합 전 오류 처리와 파일 보존 검토

Status: resolved
Type: task
Blocked by: 06, 07

[첫 버전 명세](../spec.md)에 따라 실패와 예외적인 입력에서도 기존 파일과 VM을 보호하고, 검사 결과가 실제 동작과 일치하는가?

## 판정 기준

- 기존 [Windows 일괄 검사](06-windows-roundtrip.md)의 정리와 보고서 검사를 이용해 모호한 VM 경로를 보존하고 실패를 누락하지 않는지 확인한다. 실제 Windows 실행은 알파에서 한 번에 한다.
- [변환 CLI](04-convert-cli.md)의 가짜 VBoxManage로 등록 도중 시간 초과와 소유권이 불확실할 때의 정리를 구분한다. [캐시 검사](05-boot-cache.md)에서 목록만 남은 경우를 확인한다.
- [QEMU 부팅 검사](03-ssh-workspace.md)로 최소 rootfs에서 계정 파일과 링크 대상 보존, SSH, 재부팅 후 식별자 유지를 확인한다. Windows VirtualBox의 동작 판정은 별도다.

## Standards

검토 범위는 `5274a36...98b200f`다. [파일 보존](../../../docs/adr/0002-shared-kernel-and-minimal-init.md)과 [SSH 접속 정책](../../../docs/adr/0004-ssh-and-vm-identity.md), [호스트 검증 지침](../../../docs/agents/development.md)을 적용했다.

1. [첫 부팅](../../../prototype/builder-iso/start)과 [DHCP](../../../prototype/builder-iso/dhcp)에서 머신 ID와 DNS 설정을 기록할 때 기존 링크 대상을 덮어쓸 수 있었다. 임시 파일을 만든 뒤 해당 경로만 교체한다.
2. [계정 생성](../../../prototype/builder-iso/init)에서 마지막 개행이 없는 계정 파일에 개발 계정이 이어 붙었다. 마지막 줄을 끝낸 뒤 새 계정을 추가한다.
3. [검사 보고서](../../../prototype/windows-check/report.go)에서 시리얼 출력과 실행 로그 저장에 실패해도 성공으로 보일 수 있었다. SSH에 성공한 VM의 시리얼 출력과 실행 로그 저장 여부를 검사한다.
4. [검사 도구의 정리](../../../prototype/windows-check/vm.go)에서 작업 경로의 대괄호를 패턴으로 해석해 미해제 VM 파일까지 지울 수 있었다. 디렉터리 항목을 직접 확인하고 불확실하면 보존한다.

유지보수 제안 두 건은 관련 작업 때 검토한다. [알파 06](../../alpha/issues/06-convert-defaults.md#comments)에서 공개키 경로와 내용을 한 변수에 담는 부분을, [알파 13](../../alpha/issues/13-windows-workflow.md#comments)에서 검사 도구의 NAT 규칙 문자열 중복을 다룬다.

## Spec

[변환과 첫 접속](../spec.md#변환과-첫-접속)의 동작 네 가지를 수정했다. 별도의 범위 확장은 발견하지 못했다.

1. “변환용 임시 자원을 정리한다.” [VM 등록](../../../internal/convert/build.go) 직후 응답이 끊기면 등록 상태에서 작업 폴더를 삭제할 수 있었다. UUID, 이름과 설정 경로가 일치할 때만 등록을 해제하고 불명확하면 보존 경로를 알린다.
2. “공통 부팅 구성 요소가 있으면 로컬에서 재사용하고, 없으면 확보한다.” [캐시](../../../internal/boot/store.go)에 목록만 남으면 동봉 ISO가 있어도 중단됐다. ISO가 없을 때만 다시 확보하며 해시가 맞지 않는 캐시는 거부한다.
3. “VM은 네트워크와 SSH를 준비한다.” [부팅 로그](../../../prototype/builder-iso/target-init)에 쓸 배포판 정보가 없으면 SSH 시작 전에 종료됐다. 이 정보는 있을 때만 표시한다.
4. “실패한 단계와 그로 인해 실행하지 못한 단계를 구분한다.” [입력 누락 검사](../../../prototype/windows-check/main.go)는 입력 누락과 정리 실패가 겹치면 [06의 판정 기준](06-windows-roundtrip.md#판정-기준)과 달리 통과했다. 예상한 입력 누락만 발생하고 OVA가 없을 때 통과한다.

## Comments

- 기존 동작의 수정으로 한정한다. 알파의 새 빌더 통합과 호환 목록 구현은 [별도 이슈](../../alpha/map.md#notes)에서 진행한다.
- 2026-12-26 `409b2eb`에서 최소 rootfs의 부팅 중단을 재현하고 수정했다. 격리한 QEMU에서 수정한 빌더로 최소 입력 57.39초, Alpine 3.25.1 57.72초, Ubuntu Base 24.04.5 66.06초에 각각 부팅 두 번, SSH와 sudo, 인증 거부, 재부팅 후 파일과 식별자 유지 검사를 통과했다. 최소 입력은 Alpine에서 배포판 정보와 계정 파일의 마지막 개행을 제거하고 머신 ID와 DNS 경로에 링크를 둔 테스트용 사본이다.
- `b3c449d`에서 대괄호가 포함된 경로의 미해제 VM 파일 보존, 로그 누락·쓰기 실패와 정리 오류 판정을 검사했다. `3c8d301`에서는 등록 시간 초과, 설정 경로 불일치와 조회 실패를 가짜 VBoxManage로 검사했다. 격리한 Linux VBoxManage 7.2.20에서도 등록 성공 직후 명령 실패를 주입했다. 실제 등록이 해제됐고 작업 폴더와 OVA가 남지 않았다.
- `ff600cd`에서 ISO만 삭제한 캐시의 복구를 확인했다. Go 1.27.4로 `go test ./...`, Linux와 Windows amd64 대상 `go vet ./...`, CLI 및 검사 도구 빌드를 통과했다. Windows에서 실제 부팅한 증거는 [M3](06-windows-roundtrip.md#answer)까지다.

## Answer

기준 위반 4건과 명세 불일치 4건을 수정했다. 가장 큰 위험은 각각 검사 도구가 미해제 VM 파일을 지우는 경우와 변환 중 등록 응답이 끊긴 VM의 파일을 지우는 경우였다. 두 경우 모두 불확실한 파일은 남겨 둔다.

[작업 지도](../map.md#decisions-so-far)에 따라 다음 단계는 사용자와 프로토타입의 통합 여부를 검토하는 것이다. 통합 후 [알파 03](../../alpha/issues/03-official-ova.md)을 시작한다. Windows 실사용은 [알파 13](../../alpha/issues/13-windows-workflow.md)에 묶는다.
